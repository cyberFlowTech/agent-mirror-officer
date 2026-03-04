package handlers

import (
	"fmt"
	"log"
	"strings"

	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"
)

// RechargeCommand 处理 /recharge，发起充值
func RechargeCommand(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	chatID := u.Message.Chat.ID
	userID := getUserID(u)

	log.Printf("[Payment] 充值请求 user=%s", userID)

	// TODO: 生成充值订单和链上地址
	// order, err := paymentService.CreateRechargeOrder(userID)
	// if err != nil {
	//     safeSend(bot, chatID, "生成充值地址失败了，稍后再试试？")
	//     return
	// }
	// text := fmt.Sprintf("请向以下地址转入 USDT (BSC 链)：\n\n%s\n\n"+
	//     "最低充值: 1 USDT\n到账后我会通知你~\n\n"+
	//     "订单号: %s\n有效期: 1小时", order.DepositAddress, order.OrderID)

	text := "充值功能还在开发中~\n\n" +
		"完成后你可以通过 BSC 链转入 USDT 进行充值 😊\n\n" +
		"目前大部分功能都是免费的，放心使用~"

	keyboard := agentsdk.NewInlineKeyboardMarkup(
		agentsdk.NewInlineKeyboardRow(
			agentsdk.NewInlineKeyboardButtonData("💰 查看余额", "check_balance"),
		),
	)

	safeSend(bot, chatID, text, keyboard)
}

// BalanceCommand 处理 /balance，查看余额
func BalanceCommand(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	chatID := u.Message.Chat.ID
	userID := getUserID(u)

	log.Printf("[Payment] 查询余额 user=%s", userID)

	// TODO: 查询用户余额
	// balance, err := paymentService.GetBalance(userID)
	// if err != nil {
	//     safeSend(bot, chatID, "查询余额失败了，稍后再试试？")
	//     return
	// }
	// text := fmt.Sprintf("你的余额：%.2f USDT\n\n"+
	//     "累计充值：%.2f USDT\n"+
	//     "累计消费：%.2f USDT", balance.Balance, balance.TotalRecharged, balance.TotalSpent)

	text := "余额查询功能还在开发中~ 目前大部分功能都是免费的 😊"

	keyboard := agentsdk.NewInlineKeyboardMarkup(
		agentsdk.NewInlineKeyboardRow(
			agentsdk.NewInlineKeyboardButtonData("💳 去充值", "go_recharge"),
		),
	)

	safeSend(bot, chatID, text, keyboard)
}

// TopupCommand 处理 /topup，管理员手动充值
func TopupCommand(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	chatID := u.Message.Chat.ID
	userID := getUserID(u)

	// 管理员权限检查
	if Cfg == nil || !Cfg.IsAdmin(userID) {
		safeSend(bot, chatID, "这个命令只有管理员才能用哦~")
		return
	}

	args := strings.TrimSpace(strings.TrimPrefix(u.Message.Text, "/topup"))
	if args == "" {
		safeSend(bot, chatID, "用法：/topup <用户ID> <金额>\n\n例如：/topup 123456 10")
		return
	}

	parts := strings.Fields(args)
	if len(parts) < 2 {
		safeSend(bot, chatID, "参数不对哦~ 用法：/topup <用户ID> <金额>")
		return
	}

	targetUserID := parts[0]
	amountStr := parts[1]

	log.Printf("[Payment] 管理员充值 admin=%s target=%s amount=%s", userID, targetUserID, amountStr)

	// TODO: 执行手动充值
	// amount, err := strconv.ParseFloat(amountStr, 64)
	// if err != nil || amount <= 0 {
	//     safeSend(bot, chatID, "金额格式不对~")
	//     return
	// }
	// err = paymentService.AdminTopup(targetUserID, amount, userID)
	// if err != nil {
	//     safeSend(bot, chatID, "充值失败: "+err.Error())
	//     return
	// }

	text := fmt.Sprintf("管理员充值功能开发中~\n\n目标用户: %s\n充值金额: %s USDT", targetUserID, amountStr)
	safeSend(bot, chatID, text)
}

// CheckBalanceCallback 处理查看余额回调
func CheckBalanceCallback(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.CallbackQuery == nil {
		return
	}
	bot.Send(agentsdk.NewCallback(u.CallbackQuery.ID, ""))

	chatID := getChatID(u)
	userID := getUserID(u)

	log.Printf("[Payment] 余额回调 user=%s", userID)

	// TODO: 查询余额
	safeSend(bot, chatID, "余额查询功能还在开发中~ 😊")
}

// GoRechargeCallback 处理「去充值」回调
func GoRechargeCallback(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.CallbackQuery == nil {
		return
	}
	bot.Send(agentsdk.NewCallback(u.CallbackQuery.ID, ""))

	chatID := getChatID(u)
	userID := getUserID(u)

	log.Printf("[Payment] 充值回调 user=%s", userID)

	// TODO: 生成充值地址
	safeSend(bot, chatID, "充值功能还在开发中，目前大部分功能都是免费的~ 😊")
}
