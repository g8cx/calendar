package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func ShowLogin(window fyne.Window, db interface{}) {
	// Поля ввода с ограничением символов (через OnChanged)
	loginEntry := widget.NewEntry()
	loginEntry.SetPlaceHolder("Логин")
	loginEntry.OnChanged = func(s string) {
		if len(s) > 50 {
			loginEntry.SetText(s[:50])
		}
	}

	passwordEntry := widget.NewPasswordEntry()
	passwordEntry.SetPlaceHolder("Пароль")
	passwordEntry.OnChanged = func(s string) {
		if len(s) > 100 {
			passwordEntry.SetText(s[:100])
		}
	}

	errorLabel := widget.NewLabel("")
	errorLabel.Hide()
	errorLabel.Importance = widget.DangerImportance

	loginBtn := &widget.Button{
		Text:       "Войти",
		Icon:       theme.LoginIcon(),
		Importance: widget.HighImportance,
		OnTapped: func() {
			login := loginEntry.Text
			password := passwordEntry.Text

			if login == "" {
				errorLabel.SetText("Введите логин")
				errorLabel.Show()
				return
			}
			if len(password) < 3 {
				errorLabel.SetText("Пароль должен быть не менее 3 символов")
				errorLabel.Show()
				return
			}
			if len(password) > 100 {
				errorLabel.SetText("Пароль не более 100 символов")
				errorLabel.Show()
				return
			}

			type loginDB interface {
				Login(login, password string) (int, error)
			}
			ldb, ok := db.(loginDB)
			if !ok {
				errorLabel.SetText("Ошибка: база данных не поддерживает логин")
				errorLabel.Show()
				return
			}
			userID, err := ldb.Login(login, password)
			if err != nil {
				errorLabel.SetText("Неверный логин или пароль")
				errorLabel.Show()
				return
			}
			ShowCalendar(window, db, userID, login)
		},
	}

	registerBtn := &widget.Button{
		Text: "Регистрация",
		Icon: theme.AccountIcon(),
		OnTapped: func() {
			ShowRegister(window, db)
		},
	}

	// Вертикальный блок с центрированием и отступами
	form := container.NewVBox(
		widget.NewLabelWithStyle("Календарь", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewSeparator(),
		loginEntry,
		passwordEntry,
		errorLabel,
		loginBtn,
		registerBtn,
	)

	// Добавляем большие отступы со всех сторон
	paddedForm := container.NewPadded(form)

	// Карточка с фиксированной шириной
	card := widget.NewCard("Вход в аккаунт", "Введите свои данные", paddedForm)

	window.SetContent(container.NewCenter(card))
}
