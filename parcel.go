package main

import (
	"database/sql"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	// реализуйте добавление строки в таблицу parcel, используйте данные из переменной p
	res, err := s.db.Exec("INSERT INTO parcel (client, status, address, created_at) VALUES (:cl, :stat, :addr, :creat)",
		sql.Named("cl", p.Client),
		sql.Named("stat", p.Status),
		sql.Named("addr", p.Address),
		sql.Named("creat", p.CreatedAt))
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	// верните идентификатор последней добавленной записи
	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	// реализуйте чтение строки по заданному number
	// здесь из таблицы должна вернуться только одна строка
	row := s.db.QueryRow("SELECT number, client, status, address, created_at FROM parcel WHERE number = :num", sql.Named("num", number))

	// заполните объект Parcel данными из таблицы
	p := Parcel{}

	err := row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
	if err != nil {
		return Parcel{}, err
	}

	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	// реализуйте чтение строк из таблицы parcel по заданному client
	// здесь из таблицы может вернуться несколько строк
	rows, err := s.db.Query("SELECT number, client, status, address, created_at FROM parcel WHERE client = :cl", sql.Named("cl", client))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// заполните срез Parcel данными из таблицы
	var res []Parcel

	for rows.Next() {
		p := Parcel{}
		if err := rows.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt); err != nil {
			return nil, err
		}

		res = append(res, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	// реализуйте обновление статуса в таблице parcel
	_, err := s.db.Exec("UPDATE parcel SET status = :stat WHERE number = :num",
		sql.Named("stat", status),
		sql.Named("num", number))
	return err
}

func (s ParcelStore) SetAddress(number int, address string) error {
	// реализуйте обновление адреса в таблице parcel
	// parc, err := s.Get(number)
	// if err != nil {
	// 	return err
	// }

	// менять адрес можно только если значение статуса registered
	// if parc.Status != ParcelStatusRegistered {
	// 	return errors.New("Несоответствие статуса. Обновление адреса возможно, только если значение статуса registered")
	// }

	// замена адреса
	_, err := s.db.Exec("UPDATE parcel SET address = :addr WHERE number = :num AND status = :stat",
		sql.Named("addr", address),
		sql.Named("num", number),
		sql.Named("stat", ParcelStatusRegistered))

	return err
}

func (s ParcelStore) Delete(number int) error {
	// реализуйте удаление строки из таблицы parcel
	// parc, err := s.Get(number)
	// if err != nil {
	// 	return err
	// }

	// удалять строку можно только если значение статуса registered
	// if parc.Status != ParcelStatusRegistered {
	// 	return errors.New("Несоответствие статуса. Удаление строки возможно, только если значение статуса registered")
	// }

	_, err := s.db.Exec("DELETE FROM parcel WHERE number = :num AND status = :stat",
		sql.Named("num", number),
		sql.Named("stat", ParcelStatusRegistered))

	return err
}
