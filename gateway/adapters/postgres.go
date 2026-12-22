package adapters

import (
	"database/sql"
	_ "github.com/lib/pq"
	"radar/domain"
)

type Store struct{ DB *sql.DB }

func Open(url string) (Store, error) {
	db, err := sql.Open("postgres", url)
	if err != nil {
		return Store{}, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS payments(id uuid PRIMARY KEY,cents int NOT NULL,device text NOT NULL,state text NOT NULL,score int,reason text NOT NULL DEFAULT '',created timestamptz DEFAULT now(),sent timestamptz)`)
	return Store{db}, err
}
func (s Store) Create(p domain.Payment) (domain.Payment, error) {
	_, err := s.DB.Exec("INSERT INTO payments(id,cents,device,state) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING", p.ID, p.Cents, p.Device, p.State)
	if err != nil {
		return domain.Payment{}, err
	}
	return s.Find(p.ID)
}

const query = "SELECT id,cents,device,state,score,reason FROM payments "

func scan(row interface{ Scan(...any) error }) (domain.Payment, error) {
	var p domain.Payment
	err := row.Scan(&p.ID, &p.Cents, &p.Device, &p.State, &p.Score, &p.Reason)
	if err == sql.ErrNoRows {
		err = domain.Missing
	}
	return p, err
}
func (s Store) Find(id string) (domain.Payment, error) {
	return scan(s.DB.QueryRow(query+"WHERE id=$1", id))
}
func (s Store) List() ([]domain.Payment, error) {
	items := []domain.Payment{}
	rows, err := s.DB.Query(query + "ORDER BY created DESC LIMIT 20")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		p, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}
func (s Store) SaveReview(p domain.Payment) error {
	result, err := s.DB.Exec("UPDATE payments SET state=$1,reason=$2 WHERE id=$3 AND state='revisão'", p.State, p.Reason, p.ID)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return domain.Conflict
	}
	return nil
}
