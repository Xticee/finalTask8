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
	query := `
		INSERT INTO parcel (
			client,
			status,
			address,
			created_at
		) VALUES (:client, :status, :address, :created_at)
	`

	res, err := s.db.Exec(query,
		sql.Named("client", p.Client),
		sql.Named("status", p.Status),
		sql.Named("address", p.Address),
		sql.Named("created_at", p.CreatedAt))

	if err != nil {
		fmt.Println(err)
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	p := Parcel{}
	query := `
		SELECT * FROM parcel
		WHERE
			number = :number
	`
	row := s.db.QueryRow(query, sql.Named("number", number))
	err := row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
	if err != nil {
		fmt.Println(err)
		return p, err
	}

	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	var res []Parcel
	query := `
		SELECT * FROM parcel
		WHERE client = :client
	`
	buf := Parcel{}

	row, err := s.db.Query(query, sql.Named("client", client))
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	defer row.Close()

	for row.Next() {
		row.Scan(&buf.Number, &buf.Client, &buf.Status, &buf.Address, &buf.CreatedAt)
		res = append(res, buf)
	}
	err = row.Err()
	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	query := `
		UPDATE parcel
		SET
			status = :status
		WHERE
			number = :number
	`
	_, err := s.db.Exec(query, sql.Named("status", status), sql.Named("number", number))
	if err != nil {
		fmt.Println(err)
		return err
	}

	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	query := `
		UPDATE parcel
		SET
			address = :address
		WHERE
			number = :number
	`
	_, err := s.db.Exec(query, sql.Named("address", address), sql.Named("number", number))
	if err != nil {
		fmt.Println(err)
		return err
	}

	return nil
}

func (s ParcelStore) Delete(number int) error {
	query := `
		DELETE FROM parcel
		WHERE
			number = :number
	`
	_, err := s.db.Exec(query, sql.Named("number", number))
	if err != nil {
		fmt.Println(err)
		return err
	}

	return nil
}
