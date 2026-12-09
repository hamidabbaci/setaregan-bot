package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/joho/godotenv"
)

// --- توابع کمکی ---
func sendBotMessage(bot *tgbotapi.BotAPI, chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	_, err := bot.Send(msg)
	if err != nil {
		log.Printf("خطا در ارسال پیام به %d: %v", chatID, err)
	}
}

// --- تابع اصلی برنامه ---
func main() {
	err := godotenv.Load()
	if err != nil && !os.IsNotExist(err) {
		log.Fatal("invalid .env file")
	}

	botToken := os.Getenv("BOT_TOKEN")
	apiToken := os.Getenv("API_TOKEN")
	if len(apiToken) < 32 || apiToken == botToken || botToken == "" {
		log.Fatal("Set BOT_TOKEN and a separate API_TOKEN of at least 32 characters")
	}
	address := os.Getenv("HTTP_ADDR")
	if address == "" {
		address = "127.0.0.1:9865"
	}
	adminIDStr := os.Getenv("ADMIN_ID")

	myAdminID, err := strconv.ParseInt(adminIDStr, 10, 64)
	if err != nil {
		log.Fatal("خطا: آیدی ادمین باید فقط شامل عدد باشد!")
	}

	baleEndpoint := "https://tapi.bale.ai/bot%s/%s"

	bot, err := tgbotapi.NewBotAPIWithAPIEndpoint(botToken, baleEndpoint)
	if err != nil {
		log.Fatal("Bale connection failed")
	}

	bot.Debug = false
	fmt.Printf("Authorized on account %s\n", bot.Self.UserName)

	dir := os.Getenv("DATA_DIR")
	if dir == "" {
		dir = "."
	}
	state, err := openStore(dir)
	if err != nil {
		log.Fatal("Cannot open data directory: ", err)
	}

	// --- بخش جدید: راه‌اندازی سرور API به صورت موازی با Goroutine ---
	go func() {
		http.HandleFunc("/api/history", authorized(apiToken, state.getHistoryAPI))
		http.HandleFunc("/api/push", authorized(apiToken, state.sendPushAPI(bot, myAdminID)))

		log.Printf("API listening on %s", address)
		err := http.ListenAndServe(address, nil)
		if err != nil {
			log.Fatal("خطا در راه‌اندازی سرور API: ", err)
		}
	}()
	// -----------------------------------------------------------

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message == nil {
			continue
		}

		senderID := update.Message.Chat.ID
		msgText := update.Message.Text

		if senderID != myAdminID {
			if msgText == "/start" {
				if err := state.subscribe(senderID); err != nil {
					log.Printf("subscription save failed: %v", err)
					sendBotMessage(bot, senderID, "عضویت ذخیره نشد. دوباره تلاش کنید.")
					continue
				}
				sendBotMessage(bot, senderID, "سلام! شما عضو ربات ستارگان ترید شدید و پوش مسیج‌ها را دریافت خواهید کرد.")
			}
		} else {
			if strings.HasPrefix(msgText, "push ") {
				finalMessage := strings.TrimPrefix(msgText, "push ")

				currentTime := time.Now().Format("2006-01-02 15:04:05")
				newRecord := PushMessage{
					Time: currentTime,
					Text: finalMessage,
				}

				if err := state.record(newRecord); err != nil {
					log.Printf("history save failed: %v", err)
					sendBotMessage(bot, myAdminID, "تاریخچه ذخیره نشد؛ ارسال انجام نشد.")
					continue
				}

				for _, userID := range state.recipients() {
					sendBotMessage(bot, userID, finalMessage)
					time.Sleep(35 * time.Millisecond)
				}

				sendBotMessage(bot, myAdminID, "پوش مسیج با موفقیت ارسال شد و در تاریخچه ثبت گردید!")

			} else if msgText == "history" {

				msgHistory := state.history()
				if len(msgHistory) == 0 {
					sendBotMessage(bot, myAdminID, "هنوز هیچ پیامی در تاریخچه ثبت نشده است.")
				} else {
					var historyText string = "📜 لیست پیام‌های ارسال شده:\n\n"

					for index, record := range msgHistory {
						historyText += fmt.Sprintf("شماره %d - در تاریخ [%s]:\n%s\n\n", index+1, record.Time, record.Text)
					}

					sendBotMessage(bot, myAdminID, historyText)
				}

			} else {
				sendBotMessage(bot, myAdminID, "برای ارسال پیام بنویسید:\npush پیام شما\n\nبرای دیدن تاریخچه بنویسید:\nhistory")
			}
		}
	}
}
