package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

var (
	// randSource источник псевдо случайных чисел.
	// Для повышения уникальности в качестве seed
	// используется текущее время в unix формате (в виде числа)
	randSource = rand.NewSource(time.Now().UnixNano())
	// randRange использует randSource для генерации случайных чисел
	randRange = rand.New(randSource)
)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", ":memory:") // настройте подключение к БД
	if err != nil {
		t.Fatal(err)
		return
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS parcel (
    number INTEGER PRIMARY KEY AUTOINCREMENT,
    client integer NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT "",
    address TEXT NOT NULL DEFAULT "",
    created_at TEXT NOT NULL DEFAULT ""
)`)
	require.NoError(t, err)

	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.Greater(t, id, 0)
	// get
	// получите только что добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что значения всех полей в полученном объекте совпадают со значениями полей в переменной parcel
	gotParcel, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, parcel.Client, gotParcel.Client)
	require.Equal(t, parcel.Status, gotParcel.Status)
	require.Equal(t, parcel.Address, gotParcel.Address)
	require.Equal(t, parcel.CreatedAt, gotParcel.CreatedAt)
	// delete
	// удалите добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что посылку больше нельзя получить из БД
	err = store.Delete(id)
	require.NoError(t, err)
	_, err = store.Get(id)
	require.Error(t, err)
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", ":memory:") // настройте подключение к БД
	if err != nil {
		t.Fatal(err)
		return
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS parcel (
    number INTEGER PRIMARY KEY AUTOINCREMENT,
    client integer NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT "",
    address TEXT NOT NULL DEFAULT "",
    created_at TEXT NOT NULL DEFAULT ""
)`)
	require.NoError(t, err)
	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.Greater(t, id, 0)
	// set address
	// обновите адрес, убедитесь в отсутствии ошибки
	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	require.NoError(t, err)
	// check
	// получите добавленную посылку и убедитесь, что адрес обновился
	gotParcel, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, newAddress, gotParcel.Address)
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", ":memory:") // настройте подключение к БД
	if err != nil {
		t.Fatal(err)
		return
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS parcel (
    number INTEGER PRIMARY KEY AUTOINCREMENT,
    client integer NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT "",
    address TEXT NOT NULL DEFAULT "",
    created_at TEXT NOT NULL DEFAULT ""
)`)
	require.NoError(t, err)
	store := NewParcelStore(db)
	parcel := getTestParcel()
	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.Greater(t, id, 0)
	// set status
	// обновите статус, убедитесь в отсутствии ошибки
	newStatus := "new status"
	err = store.SetStatus(id, newStatus)
	require.NoError(t, err)
	// check
	// получите добавленную посылку и убедитесь, что статус обновился
	gotParcel, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, newStatus, gotParcel.Status)
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", ":memory:") // настройте подключение к БД
	if err != nil {
		t.Fatal(err)
		return
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS parcel (
		number INTEGER PRIMARY KEY AUTOINCREMENT,
		client integer NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT "",
		address TEXT NOT NULL DEFAULT "",
		created_at TEXT NOT NULL DEFAULT ""
	)`)
	require.NoError(t, err)

	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	// задаём всем посылкам один и тот же идентификатор клиента
	client := randRange.Intn(10_000_000)
	for i := 0; i < len(parcels); i++ {
		parcels[i].Client = client
	}

	// add
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i]) // добавляем новую посылку
		require.NoError(t, err)          // проверяем отсутствие ошибки
		require.Greater(t, id, 0)        // проверяем, что id > 0

		parcels[i].Number = id     // сохраняем id в посылке
		parcelMap[id] = parcels[i] // сохраняем в map
	}

	// get by client
	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err)
	require.Len(t, storedParcels, len(parcels))
	// check
	for _, p := range storedParcels {
		original, ok := parcelMap[p.Number]
		require.True(t, ok)

		require.Equal(t, original.Client, p.Client)
		require.Equal(t, original.Status, p.Status)
		require.Equal(t, original.Address, p.Address)
		require.Equal(t, original.CreatedAt, p.CreatedAt)
	}
}
