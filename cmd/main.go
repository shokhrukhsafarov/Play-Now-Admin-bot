package main

import (
	"context"
	"fmt"
	"log"
	"project/config"
	"project/storage/cache"
	"project/storage/postgres"
	"project/telegram"
	"project/telegram/auth"
	"project/telegram/order"
	"project/telegram/request"
	"project/telegram/stadium"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	defer func() {
		if r := recover(); r != nil {
			log.Println("Recovered from panic:", r)
		}
	}()

	cfg, err := config.Init()
	if err != nil {
		log.Fatal(err)
	}

	botApi, err := tgbotapi.NewBotAPI(cfg.Telegram.BotTokenProd)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Bot started.....")
	botApi.Debug = false

	cache := cache.NewCache(5*time.Minute, 10*time.Minute)

	pg, err := postgres.NewPostgres(context.Background(), cfg)
	if err != nil {
		log.Fatal("Error connect to postgresql:", err.Error())
	}
	defer pg.CloseDB()

	auth := auth.NewAuth(botApi, cfg, pg, cache)
	stadium := stadium.NewComplex(botApi, cfg, pg, cache)
	request := request.NewRequest(botApi, cfg, pg, cache)
	order := order.NewOrder(botApi, cfg, pg, cache)
	bot := telegram.NewBot(botApi, cfg, pg, cache, auth, stadium, request, order)

	if err := bot.Start(); err != nil {
		log.Fatal(err)
	}
}
