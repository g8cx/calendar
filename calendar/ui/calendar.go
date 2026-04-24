package ui

import (
	"fmt"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"calendar/db"
)

// ColoredButton – кнопка с цветным фоном для дней календаря
type ColoredButton struct {
	widget.BaseWidget
	text     string
	color    color.Color
	selected bool
	onTapped func()
}

func NewColoredButton(text string, col color.Color, onTapped func()) *ColoredButton {
	b := &ColoredButton{text: text, color: col, selected: false, onTapped: onTapped}
	b.ExtendBaseWidget(b)
	return b
}

func (b *ColoredButton) SetSelected(selected bool) {
	if b.selected == selected {
		return
	}
	b.selected = selected
	b.Refresh()
}

func (b *ColoredButton) Tapped(*fyne.PointEvent) {
	if b.onTapped != nil {
		b.onTapped()
	}
}

func (b *ColoredButton) CreateRenderer() fyne.WidgetRenderer {
	rect := canvas.NewRectangle(b.color)
	rect.StrokeWidth = 1
	rect.StrokeColor = theme.ShadowColor()
	label := canvas.NewText(b.text, theme.ForegroundColor())
	label.Alignment = fyne.TextAlignCenter
	label.TextSize = 14
	objects := []fyne.CanvasObject{rect, label}
	return &coloredButtonRenderer{rect: rect, label: label, objects: objects}
}

type coloredButtonRenderer struct {
	rect    *canvas.Rectangle
	label   *canvas.Text
	objects []fyne.CanvasObject
}

func (r *coloredButtonRenderer) Layout(size fyne.Size) {
	r.rect.Resize(size)
	r.label.Resize(size)
	r.label.Move(fyne.NewPos(0, 0))
}

func (r *coloredButtonRenderer) MinSize() fyne.Size {
	return fyne.NewSize(50, 40)
}

func (r *coloredButtonRenderer) Refresh() {
	canvas.Refresh(r.rect)
	canvas.Refresh(r.label)
}

func (r *coloredButtonRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *coloredButtonRenderer) Destroy() {}

// CalendarUI – основной виджет календаря
type CalendarUI struct {
	db interface {
		AddEvent(userID int, title, description string, eventDate time.Time, eventTime *time.Time, color string) error
		GetEventsByMonth(userID int, year int, month int) ([]db.Event, error)
		DeleteEvent(eventID, userID int) error
	}
	userID      int
	username    string
	currentDate time.Time
	eventsMap   map[string][]db.Event
	window      fyne.Window
}

func ShowCalendar(window fyne.Window, dbInterface interface{}, userID int, username string) {
	calendarDB, ok := dbInterface.(interface {
		AddEvent(userID int, title, description string, eventDate time.Time, eventTime *time.Time, color string) error
		GetEventsByMonth(userID int, year int, month int) ([]db.Event, error)
		DeleteEvent(eventID, userID int) error
	})
	if !ok {
		errorLabel := widget.NewLabel("Ошибка: база данных не поддерживает календарь")
		window.SetContent(container.NewCenter(errorLabel))
		return
	}

	cal := &CalendarUI{
		db:          calendarDB,
		userID:      userID,
		username:    username,
		currentDate: time.Now(),
		eventsMap:   make(map[string][]db.Event),
		window:      window,
	}
	cal.loadEvents()
	window.SetContent(cal.buildCalendarUI())
}

func (c *CalendarUI) loadEvents() {
	year, month, _ := c.currentDate.Date()
	events, err := c.db.GetEventsByMonth(c.userID, year, int(month))
	if err != nil {
		fmt.Println("Ошибка загрузки событий:", err)
		return
	}
	c.eventsMap = make(map[string][]db.Event)
	for _, event := range events {
		dateKey := event.EventDate.Format("2006-01-02")
		c.eventsMap[dateKey] = append(c.eventsMap[dateKey], event)
	}
}

func hexToColor(hex string) color.Color {
	if len(hex) != 7 || hex[0] != '#' {
		return color.NRGBA{R: 76, G: 175, B: 80, A: 255}
	}
	var r, g, b uint8
	fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b)
	return color.NRGBA{R: r, G: g, B: b, A: 255}
}

func (c *CalendarUI) buildCalendarUI() fyne.CanvasObject {
	monthLabel := widget.NewLabelWithStyle(
		c.currentDate.Format("January 2006"),
		fyne.TextAlignCenter,
		fyne.TextStyle{Bold: true},
	)

	prevBtn := &widget.Button{
		Icon: theme.NavigateBackIcon(),
		OnTapped: func() {
			c.currentDate = c.currentDate.AddDate(0, -1, 0)
			c.loadEvents()
			c.window.SetContent(c.buildCalendarUI())
		},
	}
	nextBtn := &widget.Button{
		Icon: theme.NavigateNextIcon(),
		OnTapped: func() {
			c.currentDate = c.currentDate.AddDate(0, 1, 0)
			c.loadEvents()
			c.window.SetContent(c.buildCalendarUI())
		},
	}
	todayBtn := &widget.Button{
		Text: "Сегодня",
		Icon: theme.HomeIcon(),
		OnTapped: func() {
			c.currentDate = time.Now()
			c.loadEvents()
			c.window.SetContent(c.buildCalendarUI())
		},
	}
	logoutBtn := &widget.Button{
		Text: "Выйти",
		Icon: theme.LogoutIcon(),
		OnTapped: func() {
			ShowLogin(c.window, c.db)
		},
	}

	header := container.NewBorder(nil, nil, nil, nil,
		container.NewHBox(prevBtn, monthLabel, nextBtn, todayBtn, logoutBtn),
	)

	days := []string{"ПН", "ВТ", "СР", "ЧТ", "ПТ", "СБ", "ВС"}
	dayHeaders := container.NewGridWithColumns(7)
	for _, day := range days {
		label := widget.NewLabelWithStyle(day, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
		dayHeaders.Add(label)
	}

	firstDay := time.Date(c.currentDate.Year(), c.currentDate.Month(), 1, 0, 0, 0, 0, time.Local)
	offset := int(firstDay.Weekday()) - 1
	if offset < 0 {
		offset = 6
	}
	lastDay := firstDay.AddDate(0, 1, -1)
	calendarGrid := container.NewGridWithColumns(7)

	for i := 0; i < offset; i++ {
		calendarGrid.Add(widget.NewLabel(""))
	}

	today := time.Now().Format("2006-01-02")

	for day := 1; day <= lastDay.Day(); day++ {
		currentDay := time.Date(c.currentDate.Year(), c.currentDate.Month(), day, 0, 0, 0, 0, time.Local)
		dateKey := currentDay.Format("2006-01-02")
		eventsForDay := c.eventsMap[dateKey]

		var btnColor color.Color
		if dateKey == today {
			btnColor = color.NRGBA{R: 0, G: 122, B: 255, A: 255}
		} else if len(eventsForDay) > 0 {
			btnColor = hexToColor(eventsForDay[0].Color)
		} else {
			btnColor = theme.BackgroundColor()
		}

		dayBtn := NewColoredButton(fmt.Sprintf("%d", day), btnColor, func(d time.Time) func() {
			return func() {
				c.showEventDialog(d)
			}
		}(currentDay))

		calendarGrid.Add(dayBtn)
	}

	totalCells := offset + lastDay.Day()
	remainingCells := (7 - totalCells%7) % 7
	for i := 0; i < remainingCells; i++ {
		calendarGrid.Add(widget.NewLabel(""))
	}

	return container.NewBorder(header, nil, nil, nil,
		container.NewPadded(
			container.NewVBox(dayHeaders, calendarGrid),
		),
	)
}

// showEventDialog отображает события на выбранную дату с возможностью удаления
func (c *CalendarUI) showEventDialog(date time.Time) {
	dateKey := date.Format("2006-01-02")
	events := c.eventsMap[dateKey]

	content := container.NewVBox()
	titleLabel := widget.NewLabelWithStyle(date.Format("02.01.2006"), fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	content.Add(titleLabel)
	content.Add(widget.NewSeparator())

	if len(events) == 0 {
		content.Add(widget.NewLabel("Нет событий"))
	} else {
		for _, event := range events {
			eventText := fmt.Sprintf("%s", event.Title)
			if event.EventTime != nil {
				eventText = fmt.Sprintf("%s - %s", event.EventTime.Format("15:04"), event.Title)
			}
			eventLabel := widget.NewLabel(eventText)

			deleteBtn := &widget.Button{
				Text: "Удалить",
				Icon: theme.DeleteIcon(),
				OnTapped: func(e db.Event) func() {
					return func() {
						dialog.ShowConfirm("Удаление", fmt.Sprintf("Удалить событие \"%s\"?", e.Title),
							func(confirm bool) {
								if confirm {
									err := c.db.DeleteEvent(e.ID, c.userID)
									if err != nil {
										dialog.ShowError(fmt.Errorf("Ошибка удаления: %v", err), c.window)
										return
									}
									c.loadEvents()
									c.window.SetContent(c.buildCalendarUI())
									c.showEventDialog(date)
								}
							}, c.window)
					}
				}(event),
			}

			row := container.NewHBox(eventLabel, deleteBtn)
			content.Add(row)

			if event.Description != "" {
				descLabel := widget.NewLabel(fmt.Sprintf("    %s", event.Description))
				descLabel.TextStyle = fyne.TextStyle{Italic: true}
				content.Add(descLabel)
			}
		}
	}
	content.Add(widget.NewSeparator())

	addBtn := &widget.Button{
		Text: "➕ Добавить событие",
		OnTapped: func() {
			c.showAddEventDialog(date)
		},
	}
	content.Add(addBtn)

	dialog.ShowCustom("События на день", "Закрыть", container.NewPadded(content), c.window)
}

// showAddEventDialog добавляет новое событие
func (c *CalendarUI) showAddEventDialog(date time.Time) {
	titleEntry := widget.NewEntry()
	titleEntry.SetPlaceHolder("Название события")

	descEntry := widget.NewMultiLineEntry()
	descEntry.SetPlaceHolder("Описание (необязательно)")
	descEntry.SetMinRowsVisible(3)

	timeEntry := widget.NewEntry()
	timeEntry.SetPlaceHolder("Время (например, 14:30) - необязательно")
	timeEntry.OnChanged = func(s string) {
		if len(s) == 2 && s[1] != ':' {
			timeEntry.SetText(s + ":")
			timeEntry.CursorColumn = len(s) + 1
		}
	}

	selectedColor := "#34C759"

	colors := []struct {
		name string
		hex  string
	}{
		{"Красный", "#FF3B30"},
		{"Зелёный", "#34C759"},
		{"Синий", "#007AFF"},
		{"Жёлтый", "#FFCC00"},
		{"Фиолет", "#AF52DE"},
		{"Оранж", "#FF9500"},
	}

	var colorButtons []*widget.Button
	colorContainer := container.NewGridWithColumns(3)

	for i, col := range colors {
		hex := col.hex
		name := col.name
		text := name
		if hex == selectedColor {
			text = name + " ✓"
		}
		btn := widget.NewButton(text, nil)
		colorButtons = append(colorButtons, btn)
		colorContainer.Add(btn)

		idx := i
		btn.OnTapped = func() {
			selectedColor = colors[idx].hex
			for j, b := range colorButtons {
				newText := colors[j].name
				if colors[j].hex == selectedColor {
					newText = colors[j].name + " ✓"
				}
				b.SetText(newText)
			}
		}
	}

	errorLabel := widget.NewLabel("")
	errorLabel.Hide()

	var customDialog dialog.Dialog

	addBtn := &widget.Button{
		Text: "Сохранить",
		Icon: theme.ConfirmIcon(),
		OnTapped: func() {
			title := titleEntry.Text
			if title == "" {
				errorLabel.SetText("Введите название")
				errorLabel.Show()
				return
			}
			var eventTime *time.Time
			if timeEntry.Text != "" {
				parsedTime, err := time.Parse("15:04", timeEntry.Text)
				if err != nil {
					errorLabel.SetText("Неверный формат. Используйте ЧЧ:ММ (например, 14:30)")
					errorLabel.Show()
					return
				}
				eventTime = &parsedTime
			}
			err := c.db.AddEvent(c.userID, title, descEntry.Text, date, eventTime, selectedColor)
			if err != nil {
				errorLabel.SetText("Ошибка: " + err.Error())
				errorLabel.Show()
				return
			}
			c.loadEvents()
			c.window.SetContent(c.buildCalendarUI())
			if customDialog != nil {
				customDialog.Hide()
			}
		},
	}

	form := container.NewVBox(
		widget.NewLabel("Название"),
		titleEntry,
		widget.NewLabel("Описание"),
		descEntry,
		widget.NewLabel("Время (необязательно)"),
		timeEntry,
		widget.NewLabel("Цвет события"),
		colorContainer,
		errorLabel,
		addBtn,
	)

	customDialog = dialog.NewCustom("Добавить событие", "Отмена", container.NewPadded(form), c.window)
	customDialog.Resize(fyne.NewSize(400, 500))
	customDialog.Show()
}
