package main

import (
	"fmt"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type deliveryReport struct {
	Status string `json:"status"`
	Sent   int    `json:"sent"`
	Failed int    `json:"failed"`
}

func (r deliveryReport) summary() string {
	return fmt.Sprintf("ارسال موفق: %d، ناموفق: %d", r.Sent, r.Failed)
}

func (s *store) broadcast(bot *tgbotapi.BotAPI, text string) (deliveryReport, error) {
	report := deliveryReport{Status: "success"}
	if err := s.record(PushMessage{Time: time.Now().Format("2006-01-02 15:04:05"), Text: text}); err != nil {
		return report, err
	}
	ids := s.recipients()
	for i, id := range ids {
		if i > 0 {
			time.Sleep(35 * time.Millisecond)
		}
		if sendBotMessage(bot, id, text) != nil {
			report.Failed++
		} else {
			report.Sent++
		}
	}
	switch {
	case len(ids) == 0:
		report.Status = "no_recipients"
	case report.Sent == 0:
		report.Status = "failed"
	case report.Failed > 0:
		report.Status = "partial"
	}
	return report, nil
}
