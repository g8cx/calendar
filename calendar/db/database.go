package db

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

type Database struct {
	conn *sql.DB
}

type Event struct {
	ID          int        `json:"id"`
	UserID      int        `json:"user_id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	EventDate   time.Time  `json:"event_date"`
	EventTime   *time.Time `json:"event_time"`
	Color       string     `json:"color"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func Connect(host, port, user, password, dbname string) (*Database, error) {
	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	conn, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		return nil, err
	}

	err = conn.Ping()
	if err != nil {
		return nil, err
	}

	log.Println("Подключено к PostgreSQL")

	db := &Database{conn: conn}
	if err := db.initTables(); err != nil {
		log.Printf("Предупреждение: не удалось создать таблицы: %v", err)
	}
	return db, nil
}

func (db *Database) initTables() error {
	usersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		login VARCHAR(50) UNIQUE NOT NULL,
		password_hash VARCHAR(255) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	eventsTable := `
	CREATE TABLE IF NOT EXISTS events (
		id SERIAL PRIMARY KEY,
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		title VARCHAR(255) NOT NULL,
		description TEXT,
		event_date DATE NOT NULL,
		event_time TIME,
		color VARCHAR(7) DEFAULT '#4CAF50',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	if _, err := db.conn.Exec(usersTable); err != nil {
		return fmt.Errorf("ошибка создания users: %w", err)
	}
	if _, err := db.conn.Exec(eventsTable); err != nil {
		return fmt.Errorf("ошибка создания events: %w", err)
	}

	// Миграция: добавить колонку color, если её нет
	_, err := db.conn.Exec(`ALTER TABLE events ADD COLUMN IF NOT EXISTS color VARCHAR(7) DEFAULT '#4CAF50'`)
	if err != nil {
		log.Printf("Предупреждение: не удалось добавить колонку color: %v", err)
	}

	log.Println("Таблицы проверены/созданы")
	return nil
}

func (db *Database) Close() {
	db.conn.Close()
}

func (db *Database) Register(login, password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("ошибка хэширования: %w", err)
	}
	query := `INSERT INTO users (login, password_hash) VALUES ($1, $2)`
	_, err = db.conn.Exec(query, login, string(hashedPassword))
	return err
}

func (db *Database) Login(login, password string) (int, error) {
	var userID int
	var hashedPassword string
	query := `SELECT id, password_hash FROM users WHERE login = $1`
	err := db.conn.QueryRow(query, login).Scan(&userID, &hashedPassword)
	if err != nil {
		return 0, fmt.Errorf("неверный логин или пароль")
	}
	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		return 0, fmt.Errorf("неверный логин или пароль")
	}
	return userID, nil
}

// AddEvent теперь принимает цвет
func (db *Database) AddEvent(userID int, title, description string, eventDate time.Time, eventTime *time.Time, color string) error {
	query := `INSERT INTO events (user_id, title, description, event_date, event_time, color) 
              VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := db.conn.Exec(query, userID, title, description, eventDate, eventTime, color)
	return err
}

// GetEventsByMonth возвращает события с цветом
func (db *Database) GetEventsByMonth(userID int, year int, month int) ([]Event, error) {
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	endDate := startDate.AddDate(0, 1, 0)

	query := `SELECT id, title, description, event_date, event_time, color, created_at 
              FROM events 
              WHERE user_id = $1 AND event_date >= $2 AND event_date < $3
              ORDER BY event_date, event_time`

	rows, err := db.conn.Query(query, userID, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []Event
	for rows.Next() {
		var e Event
		var eventTime sql.NullTime
		err := rows.Scan(&e.ID, &e.Title, &e.Description, &e.EventDate, &eventTime, &e.Color, &e.CreatedAt)
		if err != nil {
			return nil, err
		}
		if eventTime.Valid {
			e.EventTime = &eventTime.Time
		}
		events = append(events, e)
	}
	return events, nil
}

func (db *Database) DeleteEvent(eventID, userID int) error {
	query := `DELETE FROM events WHERE id = $1 AND user_id = $2`
	_, err := db.conn.Exec(query, eventID, userID)
	return err
}

func (db *Database) UpdateEvent(eventID, userID int, title, description string, eventDate time.Time, eventTime *time.Time, color string) error {
	query := `UPDATE events 
              SET title = $1, description = $2, event_date = $3, event_time = $4, color = $5, updated_at = NOW()
              WHERE id = $6 AND user_id = $7`
	_, err := db.conn.Exec(query, title, description, eventDate, eventTime, color, eventID, userID)
	return err
}
