package payment

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log"
	"strings"
	"time"

	"history-mirror-officer-go/internal/repository/sqlite"
)

// Manager 管理用户余额、充值订单和消费记录。
type Manager struct{}

func NewManager() *Manager {
	return &Manager{}
}

func (m *Manager) GetBalance(userID string) (float64, error) {
	var balance float64
	err := sqlite.GetDB().QueryRow(
		"SELECT balance FROM user_balances WHERE user_id = ?", userID,
	).Scan(&balance)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return balance, err
}

func (m *Manager) GetBalanceInfo(userID string) (map[string]interface{}, error) {
	var balance, totalRecharged, totalSpent float64
	err := sqlite.GetDB().QueryRow(
		"SELECT balance, total_recharged, total_spent FROM user_balances WHERE user_id = ?",
		userID,
	).Scan(&balance, &totalRecharged, &totalSpent)
	if err == sql.ErrNoRows {
		return map[string]interface{}{
			"user_id":          userID,
			"balance":          0.0,
			"total_recharged":  0.0,
			"total_spent":      0.0,
		}, nil
	}
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"user_id":          userID,
		"balance":          balance,
		"total_recharged":  totalRecharged,
		"total_spent":      totalSpent,
	}, nil
}

func (m *Manager) AddBalance(userID string, amount float64, txHash string) (float64, error) {
	if amount <= 0 {
		return 0, fmt.Errorf("充值金额必须大于 0")
	}
	db := sqlite.GetDB()
	_, err := db.Exec(
		`INSERT INTO user_balances (user_id, balance, total_recharged, updated_at)
		 VALUES (?, ?, ?, datetime('now','localtime'))
		 ON CONFLICT(user_id) DO UPDATE SET
		   balance = balance + excluded.balance,
		   total_recharged = total_recharged + excluded.total_recharged,
		   updated_at = datetime('now','localtime')`,
		userID, amount, amount,
	)
	if err != nil {
		return 0, err
	}
	newBalance, err := m.GetBalance(userID)
	if err != nil {
		return 0, err
	}
	log.Printf("💰 充值成功 | 用户: %s | 金额: %.4f USDT | 新余额: %.4f | tx: %s", userID, amount, newBalance, txHash)
	return newBalance, nil
}

func (m *Manager) DeductBalance(userID string, amount float64, feature string) error {
	if amount <= 0 {
		return nil
	}
	db := sqlite.GetDB()

	balance, err := m.GetBalance(userID)
	if err != nil {
		return err
	}
	if balance < amount {
		log.Printf("💸 余额不足 | 用户: %s | 需要: %.4f | 当前: %.4f", userID, amount, balance)
		return fmt.Errorf("余额不足: 需要 %.4f，当前 %.4f", amount, balance)
	}

	if _, err := db.Exec(
		`UPDATE user_balances
		 SET balance = balance - ?, total_spent = total_spent + ?, updated_at = datetime('now','localtime')
		 WHERE user_id = ?`,
		amount, amount, userID,
	); err != nil {
		return err
	}

	if _, err := db.Exec(
		"INSERT INTO spend_records (user_id, feature, amount) VALUES (?, ?, ?)",
		userID, feature, amount,
	); err != nil {
		return err
	}

	newBalance, _ := m.GetBalance(userID)
	log.Printf("💸 消费扣费 | 用户: %s | 功能: %s | 扣费: %.4f USDT | 余额: %.4f", userID, feature, amount, newBalance)
	return nil
}

// CreateRechargeOrder 创建充值订单，返回订单号。
func (m *Manager) CreateRechargeOrder(userID, depositAddress string) (string, error) {
	db := sqlite.GetDB()

	// 过期该用户之前未完成的订单
	if _, err := db.Exec(
		`UPDATE recharge_orders SET status='expired', expired_at=datetime('now','localtime')
		 WHERE user_id = ? AND status = 'pending'`,
		userID,
	); err != nil {
		return "", err
	}

	orderID := fmt.Sprintf("R%s%s", time.Now().Format("20060102150405"), randomHex(3))
	_, err := db.Exec(
		`INSERT INTO recharge_orders (user_id, order_id, amount, deposit_address, status)
		 VALUES (?, ?, 0, ?, 'pending')`,
		userID, orderID, depositAddress,
	)
	if err != nil {
		return "", err
	}
	log.Printf("📋 创建充值订单 | 用户: %s | 订单: %s", userID, orderID)
	return orderID, nil
}

// ConfirmOrderByAddress 通过充值地址确认订单并增加余额。
func (m *Manager) ConfirmOrderByAddress(address, txHash, fromAddress string, amount float64) error {
	db := sqlite.GetDB()

	// 检查 txHash 是否已被使用
	if txHash != "" {
		var existID int64
		err := db.QueryRow(
			"SELECT id FROM recharge_orders WHERE tx_hash = ? AND status IN ('confirmed','swept')",
			txHash,
		).Scan(&existID)
		if err == nil {
			return nil // 已处理
		}
		if err != sql.ErrNoRows {
			return err
		}
	}

	// 查找 pending 订单
	var orderID, userID string
	err := db.QueryRow(
		`SELECT order_id, user_id FROM recharge_orders
		 WHERE deposit_address = ? AND status = 'pending'
		 ORDER BY created_at DESC LIMIT 1`,
		address,
	).Scan(&orderID, &userID)

	if err == sql.ErrNoRows {
		// 无 pending 订单 → 通过地址反查 user_id（查 user_wallets 表）
		err2 := db.QueryRow("SELECT user_id FROM user_wallets WHERE address = ?", address).Scan(&userID)
		if err2 != nil {
			log.Printf("⚠️ 未知充值地址: %s", address)
			return fmt.Errorf("未知充值地址: %s", address)
		}
		orderID = fmt.Sprintf("A%s%s", time.Now().Format("20060102150405"), randomHex(3))
		if _, err := db.Exec(
			`INSERT INTO recharge_orders (user_id, order_id, amount, deposit_address, status, tx_hash, from_address, confirmed_at)
			 VALUES (?, ?, ?, ?, 'confirmed', ?, ?, datetime('now','localtime'))`,
			userID, orderID, amount, address, txHash, fromAddress,
		); err != nil {
			return err
		}
	} else if err != nil {
		return err
	} else {
		// 更新已有订单
		if _, err := db.Exec(
			`UPDATE recharge_orders SET status='confirmed', amount=?, tx_hash=?, from_address=?, confirmed_at=datetime('now','localtime')
			 WHERE order_id = ?`,
			amount, txHash, fromAddress, orderID,
		); err != nil {
			return err
		}
	}

	// 增加余额
	if _, err := m.AddBalance(userID, amount, txHash); err != nil {
		return err
	}
	log.Printf("✅ 充值确认 | 订单: %s | 地址: %s | 金额: %.4f USDT", orderID, address, amount)
	return nil
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return strings.ToUpper(hex.EncodeToString(b))
}
