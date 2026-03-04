package chain

import (
	"database/sql"
	"fmt"
	"log"
	"sync"
	"time"

	"history-mirror-officer-go/internal/config"
	"history-mirror-officer-go/internal/repository/sqlite"
	"history-mirror-officer-go/internal/services/payment"

	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"
)

// Transfer 表示一笔链上 USDT 转账记录。
type Transfer struct {
	TxHash      string
	FromAddress string
	ToAddress   string
	Amount      float64
	BlockNumber uint64
}

// CheckNewTransfers 查询指定地址列表的 USDT 转入记录。
// 设为包级函数变量，便于测试时替换，也方便后续接入真实 BSC RPC。
//
// TODO: 实现真实的 BSC RPC 查询逻辑：
//  1. 使用 go-ethereum/ethclient 连接 https://bsc-dataseed.binance.org/
//  2. 构造 FilterQuery，过滤 ERC20 Transfer(address,address,uint256) 事件
//  3. 合约地址: 0x55d398326f99059fF775485246999027B3197955 (BSC USDT)
//  4. 只保留 to 地址在 addresses 中的记录
//  5. 解析 event log 得到 fromAddr, toAddr, amount
var CheckNewTransfers = func(contractAddress string, addresses []string) ([]Transfer, error) {
	return nil, nil
}

// Monitor 轮询 BSC 链上的 USDT 转账，自动确认充值订单。
type Monitor struct {
	cfg     *config.Config
	payment *payment.Manager
	bot     *agentsdk.AgentAPI
	stopCh  chan struct{}
	running bool
	mu      sync.Mutex
}

func NewMonitor(cfg *config.Config, pm *payment.Manager) *Monitor {
	return &Monitor{
		cfg:     cfg,
		payment: pm,
		stopCh:  make(chan struct{}),
	}
}

func (m *Monitor) SetBot(bot *agentsdk.AgentAPI) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.bot = bot
}

func (m *Monitor) Start() error {
	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return fmt.Errorf("链上监听已在运行")
	}
	m.running = true
	m.mu.Unlock()

	interval := time.Duration(m.cfg.ChainPollInterval) * time.Second
	if interval < 5*time.Second {
		interval = 5 * time.Second
	}

	go m.pollLoop(interval)
	log.Printf("⛓️ 链上监听已启动 | 轮询间隔: %v", interval)
	return nil
}

func (m *Monitor) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.running {
		return nil
	}
	close(m.stopCh)
	m.running = false
	log.Println("⛓️ 链上监听已停止")
	return nil
}

func (m *Monitor) pollLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-m.stopCh:
			return
		case <-ticker.C:
			if err := m.pollOnce(); err != nil {
				log.Printf("⛓️ 轮询出错: %v", err)
			}
		}
	}
}

// pollOnce 执行一次完整的轮询：查询 pending 地址 → 检查链上转账 → 确认订单 → 过期超时订单
func (m *Monitor) pollOnce() error {
	pendingAddresses, err := m.getPendingDepositAddresses()
	if err != nil {
		return fmt.Errorf("查询 pending 地址失败: %w", err)
	}
	if len(pendingAddresses) == 0 {
		return nil
	}

	transfers, err := CheckNewTransfers(m.cfg.BSCUSDTContract, pendingAddresses)
	if err != nil {
		return fmt.Errorf("查询链上转账失败: %w", err)
	}

	for _, tx := range transfers {
		if err := m.processTransfer(tx); err != nil {
			log.Printf("⛓️ 处理转账失败 | tx: %s | err: %v", tx.TxHash, err)
			continue
		}
	}

	if err := m.expireOldOrders(); err != nil {
		log.Printf("⛓️ 过期旧订单失败: %v", err)
	}

	return nil
}

func (m *Monitor) getPendingDepositAddresses() ([]string, error) {
	db := sqlite.GetDB()
	rows, err := db.Query(
		"SELECT DISTINCT deposit_address FROM recharge_orders WHERE status = 'pending' AND deposit_address IS NOT NULL",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var addrs []string
	for rows.Next() {
		var addr string
		if err := rows.Scan(&addr); err != nil {
			return nil, err
		}
		addrs = append(addrs, addr)
	}
	return addrs, rows.Err()
}

func (m *Monitor) processTransfer(tx Transfer) error {
	if err := m.payment.ConfirmOrderByAddress(tx.ToAddress, tx.TxHash, tx.FromAddress, tx.Amount); err != nil {
		return err
	}

	log.Printf("⛓️ 检测到充值 | 地址: %s | 金额: %.4f USDT | tx: %s", tx.ToAddress, tx.Amount, tx.TxHash)

	m.notifyUser(tx.ToAddress, tx.Amount)
	return nil
}

// notifyUser 通过充值地址反查用户，发送到账通知。
func (m *Monitor) notifyUser(address string, amount float64) {
	m.mu.Lock()
	bot := m.bot
	m.mu.Unlock()

	if bot == nil {
		return
	}

	db := sqlite.GetDB()
	var userID string
	err := db.QueryRow("SELECT user_id FROM user_wallets WHERE address = ?", address).Scan(&userID)
	if err != nil {
		if err != sql.ErrNoRows {
			log.Printf("⛓️ 反查用户失败 | 地址: %s | err: %v", address, err)
		}
		return
	}

	// TODO: 需要 chatID 才能通过 bot.Send() 推送消息，当前 user_wallets 表未存储 chatID。
	// 生产环境应在用户首次交互时记录 user_id → chatID 的映射。
	log.Printf("⛓️ 充值到账待通知 | 用户: %s | 金额: %.4f USDT", userID, amount)
}

// expireOldOrders 将超过配置时间仍为 pending 的订单标记为 expired。
func (m *Monitor) expireOldOrders() error {
	db := sqlite.GetDB()
	expire := m.cfg.RechargeOrderExpire
	if expire <= 0 {
		expire = 3600
	}
	_, err := db.Exec(
		fmt.Sprintf(
			`UPDATE recharge_orders SET status='expired', expired_at=datetime('now','localtime')
			 WHERE status='pending' AND created_at < datetime('now','localtime','-%d seconds')`,
			expire,
		),
	)
	return err
}
