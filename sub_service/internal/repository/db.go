package repository

import (
	"database/sql"
	"fmt"
	"sub_service/internal/service"
	"sub_service/logging"

	_ "github.com/lib/pq" // PostgreSQL driver
)

// sql connection wrapper, responsible for all db operations
type Repository struct {
	DB *sql.DB
}

// connection to postgress
func Connect(host, port, user, password, dbname, sslmode string) (*Repository, error) {
	//connection string
	dsn := "host=" + host +
		" port=" + port +
		" user=" + user +
		" password=" + password +
		" dbname=" + dbname +
		" sslmode=" + sslmode

	logging.Logger.Info("db connecting", "host", host, "port", port, "dbname", dbname)

	// Open a database connection
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		logging.Logger.Error("db connection failed", "error", err)
		return nil, err
	}

	// Attempt connection
	pingErr := db.Ping()
	if pingErr != nil {
		logging.Logger.Error("database did not respond to ping", "error", pingErr)
		return nil, pingErr
	}

	logging.Logger.Info("db connected successfully")
	return &Repository{DB: db}, nil
}

// Create subscription, return ID
func (r *Repository) CreateSubscription(sub service.Subscription) (string, error) {

	logging.Logger.Info("db create subscription",
		"service", sub.ServiceName,
		"user_id", sub.UserID,
		"start_date", sub.StartDate,
		"end_date", sub.EndDate,
	)

	// SQL insert query with RETURNING id to get the new row's ID
	query := `
        INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id;
    `

	var id string

	// QueryRow executes the query and expects exactly one row back
	err := r.DB.QueryRow(
		query,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		sub.StartDate,
		sub.EndDate,
	).Scan(&id)

	if err != nil {
		logging.Logger.Error("db create failed", "error", err)
		return "", err
	}

	logging.Logger.Info("db create success", "id", id)
	return id, nil
}

// Close database connection.
func (r *Repository) Close() error {
	logging.Logger.Info("db closing connection")
	return r.DB.Close()
}

// returns all subscriptions ordered by start_date in descending order.
func (r *Repository) ListSubscriptions() ([]service.Subscription, error) {
	logging.Logger.Info("db list subscriptions")

	// Query returns multiple rows
	rows, err := r.DB.Query(`
        SELECT id, service_name, price, user_id, start_date, end_date
        FROM subscriptions
        ORDER BY start_date DESC
    `)

	if err != nil {
		logging.Logger.Error("db list failed", "error", err)
		return nil, err
	}
	defer rows.Close()

	var subs []service.Subscription

	// Iterate through all rows
	for rows.Next() {
		var sub service.Subscription
		var endDate *string // nullable column

		// Scan maps DB columns → struct fields
		if err := rows.Scan(
			&sub.ID,
			&sub.ServiceName,
			&sub.Price,
			&sub.UserID,
			&sub.StartDate,
			&endDate,
		); err != nil {
			logging.Logger.Error("db scan failed", "error", err)
			return nil, err
		}

		sub.EndDate = endDate
		subs = append(subs, sub)
	}

	// Check for errors during iteration
	if err := rows.Err(); err != nil {
		logging.Logger.Error("db rows error", "error", err)
		return nil, err
	}

	logging.Logger.Info("db list success", "count", len(subs))
	return subs, nil
}

// Get subscription by ID, return error if not found
func (r *Repository) GetSubscriptionByID(id string) (*service.Subscription, error) {
	logging.Logger.Info("db get subscription", "id", id)

	row := r.DB.QueryRow(`
        SELECT id, service_name, price, user_id, start_date, end_date
        FROM subscriptions
        WHERE id = $1
    `, id)

	var sub service.Subscription
	var endDate *string

	// Scan single row
	err := row.Scan(
		&sub.ID,
		&sub.ServiceName,
		&sub.Price,
		&sub.UserID,
		&sub.StartDate,
		&endDate,
	)
	if err != nil {
		logging.Logger.Error("db get failed", "id", id, "error", err)
		return nil, err
	}

	sub.EndDate = endDate

	logging.Logger.Info("db get success", "id", id)
	return &sub, nil
}

// updates fields of subscription.
func (r *Repository) UpdateSubscription(sub service.Subscription) error {
	logging.Logger.Info("db update subscription",
		"id", sub.ID,
		"service", sub.ServiceName,
		"user_id", sub.UserID,
	)

	// Exec is used for UPDATE/DELETE (no returned rows)
	_, err := r.DB.Exec(`
        UPDATE subscriptions
        SET service_name = $1,
            price = $2,
            user_id = $3,
            start_date = $4,
            end_date = $5
        WHERE id = $6
    `,
		sub.ServiceName,
		sub.Price,
		sub.UserID,
		sub.StartDate,
		sub.EndDate,
		sub.ID,
	)

	if err != nil {
		logging.Logger.Error("db update failed", "id", sub.ID, "error", err)
		return err
	}

	logging.Logger.Info("db update success", "id", sub.ID)
	return nil
}

// DeleteSubscription removes a subscription by ID.
func (r *Repository) DeleteSubscription(id string) error {
	logging.Logger.Info("db delete subscription", "id", id)

	_, err := r.DB.Exec(`
        DELETE FROM subscriptions
        WHERE id = $1
    `, id)

	if err != nil {
		logging.Logger.Error("db delete failed", "id", id, "error", err)
		return err
	}

	logging.Logger.Info("db delete success", "id", id)
	return nil
}

// Calculates total price
func (r *Repository) CalculateTotalCost(from, to, userID, serviceName string) (int, error) {
	logging.Logger.Info("db calculate total cost",
		"from", from,
		"to", to,
		"user_id", userID,
		"service_name", serviceName,
	)

	//subscriptions active between two dates
	query := `
        SELECT COALESCE(SUM(price), 0)
        FROM subscriptions
        WHERE start_date <= $1
          AND (end_date IS NULL OR end_date >= $2)
    `

	// Querry args
	args := []interface{}{to, from}
	argIndex := 3

	//filter: user_id
	if userID != "" {
		query += fmt.Sprintf(" AND user_id = $%d", argIndex)
		args = append(args, userID)
		argIndex++
	}

	//filter: service_name
	if serviceName != "" {
		query += fmt.Sprintf(" AND service_name = $%d", argIndex)
		args = append(args, serviceName)
	}

	var total int

	// Execute querry and scan result
	err := r.DB.QueryRow(query, args...).Scan(&total)
	if err != nil {
		logging.Logger.Error("db total cost failed", "error", err)
		return 0, err
	}

	logging.Logger.Info("db total cost success", "total", total)
	return total, nil
}
