package main

import (
	"database/sql"
	"fmt"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	const op = "repository.Add"

	const query = `
	INSERT INTO parcel 
	(client, status, address, created_at) 
	VALUES 
	(:client, :status, :address, :created_at)`

	res, err := s.db.Exec(query,
		sql.Named("client", p.Client),
		sql.Named("status", p.Status),
		sql.Named("address", p.Address),
		sql.Named("created_at", p.CreatedAt),
	)
	if err != nil {
		return 0, fmt.Errorf("path: %s error: %w", op, err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("path: %s error: %w", op, err)
	}

	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	const op = "repository.Get"

	const query = `
	SELECT number, client, status, address, created_at 
	FROM parcel
	WHERE number = :number`

	p := Parcel{}
	err := s.db.QueryRow(query,
		sql.Named("number", number),
	).Scan(
		&p.Number,
		&p.Client,
		&p.Status,
		&p.Address,
		&p.CreatedAt,
	)
	if err != nil {
		return Parcel{}, fmt.Errorf("path: %s error: %w", op, err)
	}

	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	const op = "repository.GetByClient"

	const query = `
	SELECT number, client, status, address, created_at 
	FROM parcel
	WHERE client = :client`

	rows, err := s.db.Query(query,
		sql.Named("client", client),
	)
	if err != nil {
		return nil, fmt.Errorf("path: %s error: %w", op, err)
	}
	defer rows.Close()

	var res []Parcel
	for rows.Next() {
		var p Parcel

		err := rows.Scan(
			&p.Number,
			&p.Client,
			&p.Status,
			&p.Address,
			&p.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("path: %s error: %w", op, err)
		}

		res = append(res, p)
	}

	err = rows.Err()
	if err != nil {
		return nil, fmt.Errorf("path: %s error: %w", op, err)
	}

	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	const op = "repository.SetStatus"

	const query = `
	UPDATE parcel 
	SET status = :status 
	WHERE number = :number`

	_, err := s.db.Exec(query,
		sql.Named("status", status),
		sql.Named("number", number),
	)
	if err != nil {
		return fmt.Errorf("path: %s error: %w", op, err)
	}

	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	const op = "repository.SetAddress"

	const query = `
	UPDATE parcel 
	SET address = :address 
	WHERE (number = :number AND status = "registered")`

	_, err := s.db.Exec(query,
		sql.Named("address", address),
		sql.Named("number", number),
	)
	if err != nil {
		return fmt.Errorf("path: %s error: %w", op, err)
	}

	return nil
}

func (s ParcelStore) Delete(number int) error {
	const op = "repository.Delete"

	const query = `
	DELETE FROM parcel 
	WHERE (number = :number AND status = "registered")`

	_, err := s.db.Exec(query,
		sql.Named("number", number),
	)
	if err != nil {
		return fmt.Errorf("path: %s error: %w", op, err)
	}

	return nil
}
