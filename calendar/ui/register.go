package ui

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func ShowRegister(window fyne.Window, db interface{}) {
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

	confirmPasswordEntry := widget.NewPasswordEntry()
	confirmPasswordEntry.SetPlaceHolder("Подтвердите пароль")
	confirmPasswordEntry.OnChanged = func(s string) {
		if len(s) > 100 {
			confirmPasswordEntry.SetText(s[:100])
		}
	}

	errorLabel := widget.NewLabel("")
	errorLabel.Hide()
	errorLabel.Importance = widget.DangerImportance

	successLabel := widget.NewLabel("")
	successLabel.Hide()
	successLabel.Importance = widget.SuccessImportance

	registerBtn := &widget.Button{
		Text:       "Зарегистрироваться",
		Icon:       theme.ConfirmIcon(),
		Importance: widget.HighImportance,
		OnTapped: func() {
			login := loginEntry.Text
			password := passwordEntry.Text
			confirm := confirmPasswordEntry.Text

			if login == "" {
				errorLabel.SetText("Введите логин")
				errorLabel.Show()
				successLabel.Hide()
				return
			}
			if len(login) > 50 {
				errorLabel.SetText("Логин не более 50 символов")
				errorLabel.Show()
				successLabel.Hide()
				return
			}
			if password == "" {
				errorLabel.SetText("Введите пароль")
				errorLabel.Show()
				successLabel.Hide()
				return
			}
			if len(password) < 3 {
				errorLabel.SetText("Пароль должен быть не менее 3 символов")
				errorLabel.Show()
				successLabel.Hide()
				return
			}
			if len(password) > 100 {
				errorLabel.SetText("Пароль не более 100 символов")
				errorLabel.Show()
				successLabel.Hide()
				return
			}
			if password != confirm {
				errorLabel.SetText("Пароли не совпадают")
				errorLabel.Show()
				successLabel.Hide()
				return
			}

			type registerDB interface {
				Register(login, password string) error
			}
			rdb, ok := db.(registerDB)
			if !ok {
				errorLabel.SetText("Ошибка: база данных не поддерживает регистрацию")
				errorLabel.Show()
				return
			}
			err := rdb.Register(login, password)
			if err != nil {
				errorLabel.SetText("Ошибка: " + err.Error())
				errorLabel.Show()
				successLabel.Hide()
				return
			}
			successLabel.SetText("Регистрация успешна! Войдите в аккаунт.")
			successLabel.Show()
			errorLabel.Hide()

			go func() {
				time.Sleep(2 * time.Second)
				ShowLogin(window, db)
			}()
		},
	}

	backBtn := &widget.Button{
		Text: "Назад",
		Icon: theme.NavigateBackIcon(),
		OnTapped: func() {
			ShowLogin(window, db)
		},
	}

	// Вертикальный блок
	form := container.NewVBox(
		widget.NewLabelWithStyle("Регистрация", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewSeparator(),
		loginEntry,
		passwordEntry,
		confirmPasswordEntry,
		errorLabel,
		successLabel,
		registerBtn,
		backBtn,
	)

	paddedForm := container.NewPadded(form)
	card := widget.NewCard("Создание аккаунта", "Придумайте логин и пароль", paddedForm)

	window.SetContent(container.NewCenter(card))
}
