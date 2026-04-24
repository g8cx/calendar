package main

import (
	"calendar/db"
	"calendar/server"
	"calendar/ui"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/theme"
)

func main() {
	database, err := db.Connect("localhost", "5432", "postgres", "", "calendar")
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}
	defer database.Close()

	srv := server.NewAPIServer(database)

	// HTTP сервер
	go func() {
		log.Println("HTTP сервер запускается на :8080")

		if err := srv.Start(8080); err != nil {
			// ❗ НЕ log.Fatal — иначе ты убиваешь всё приложение
			log.Println("HTTP сервер ошибка:", err)
		}
	}()

	// UI
	a := app.New()
	a.Settings().SetTheme(theme.DarkTheme())

	w := a.NewWindow("Календарь")
	w.Resize(fyne.NewSize(400, 680))
	w.CenterOnScreen()

	ui.ShowLogin(w, database)

	w.ShowAndRun()
}
