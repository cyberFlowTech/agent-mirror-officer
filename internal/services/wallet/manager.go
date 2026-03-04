package wallet

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log"

	"history-mirror-officer-go/internal/config"
	"history-mirror-officer-go/internal/repository/sqlite"
)

// Manager 管理 HD 热钱包，从同一组助记词为每个用户派生独立的充值地址。
type Manager struct {
	cfg *config.Config
}

func NewManager(cfg *config.Config) *Manager {
	return &Manager{cfg: cfg}
}

// GetOrCreateWallet 获取或创建用户专属钱包（从助记词派生）。
// 返回 {"user_id": "...", "wallet_index": N, "address": "0x..."}
func (m *Manager) GetOrCreateWallet(userID string) (map[string]interface{}, error) {
	db := sqlite.GetDB()

	var walletIndex int
	var address string
	err := db.QueryRow(
		"SELECT wallet_index, address FROM user_wallets WHERE user_id = ?",
		userID,
	).Scan(&walletIndex, &address)

	if err == nil {
		return map[string]interface{}{
			"user_id":      userID,
			"wallet_index": walletIndex,
			"address":      address,
		}, nil
	}
	if err != sql.ErrNoRows {
		return nil, fmt.Errorf("查询钱包失败: %w", err)
	}

	// wallet_index 从数据库中已有的最大值递增
	var maxIndex sql.NullInt64
	if err := db.QueryRow("SELECT MAX(wallet_index) FROM user_wallets").Scan(&maxIndex); err != nil {
		return nil, fmt.Errorf("查询最大索引失败: %w", err)
	}
	newIndex := 0
	if maxIndex.Valid {
		newIndex = int(maxIndex.Int64) + 1
	}

	newAddr, err := m.deriveAddress(newIndex)
	if err != nil {
		return nil, fmt.Errorf("派生地址失败: %w", err)
	}

	if _, err := db.Exec(
		"INSERT INTO user_wallets (user_id, wallet_index, address) VALUES (?, ?, ?)",
		userID, newIndex, newAddr,
	); err != nil {
		return nil, fmt.Errorf("创建钱包记录失败: %w", err)
	}

	log.Printf("🔑 创建用户钱包 | 用户: %s | 索引: %d | 地址: %s", userID, newIndex, newAddr)

	return map[string]interface{}{
		"user_id":      userID,
		"wallet_index": newIndex,
		"address":      newAddr,
	}, nil
}

// BuildSweepTx 构造归集交易参数，将用户热钱包中的 USDT 转入冷钱包。
func (m *Manager) BuildSweepTx(fromAddress string, amount float64) (map[string]interface{}, error) {
	if m.cfg.BSCWalletAddress == "" {
		return nil, fmt.Errorf("冷钱包地址（BSC_WALLET_ADDRESS）未配置")
	}

	sweepAmount := amount - m.cfg.SweepGasReserveBNB
	if sweepAmount <= 0 {
		return nil, fmt.Errorf("金额 %.6f 不足以覆盖 gas 预留 %.6f", amount, m.cfg.SweepGasReserveBNB)
	}

	return map[string]interface{}{
		"from":        fromAddress,
		"to":          m.cfg.BSCWalletAddress,
		"amount":      sweepAmount,
		"token":       m.cfg.BSCUSDTContract,
		"gas_reserve": m.cfg.SweepGasReserveBNB,
	}, nil
}

// BuildGasDistributeTx 构造 Gas 分发交易参数，从冷钱包向热钱包转入 BNB 以支付后续链上操作的 gas。
func (m *Manager) BuildGasDistributeTx(toAddress string, gasAmount float64) (map[string]interface{}, error) {
	if m.cfg.BSCWalletAddress == "" {
		return nil, fmt.Errorf("冷钱包地址（BSC_WALLET_ADDRESS）未配置")
	}

	return map[string]interface{}{
		"from":   m.cfg.BSCWalletAddress,
		"to":     toAddress,
		"amount": gasAmount,
		"type":   "native_bnb",
	}, nil
}

// deriveAddress 从助记词和索引派生钱包地址。
//
// TODO: 生产环境应使用完整的 BIP-44 派生链路：
//  1. go-bip39: bip39.NewSeedWithErrorChecking(mnemonic, "") → seed
//  2. hdkeychain: hdkeychain.NewMaster(seed, chaincfg.MainNetParams) → masterKey
//  3. 按路径 m/44'/60'/0'/0/{index} 逐层 Derive
//  4. go-ethereum/crypto: ecdsa.PrivateKey → crypto.PubkeyToAddress(pubkey)
//
// 当前实现使用 SHA256(mnemonic:index) 简化派生，地址格式兼容 0x 但并非真实的 secp256k1 地址。
// 仅适用于开发/测试阶段。
func (m *Manager) deriveAddress(index int) (string, error) {
	if m.cfg.HDMnemonic == "" {
		return "", fmt.Errorf("HD_MNEMONIC 未配置")
	}

	// 用助记词+索引生成确定性种子
	seed := sha256.Sum256([]byte(fmt.Sprintf("%s:%d", m.cfg.HDMnemonic, index)))

	// 再哈希一次得到地址（取后 20 字节模拟以太坊地址长度）
	addrHash := sha256.Sum256(seed[:])
	address := "0x" + hex.EncodeToString(addrHash[12:])

	return address, nil
}
