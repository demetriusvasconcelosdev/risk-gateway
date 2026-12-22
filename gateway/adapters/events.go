package adapters

import (
	"context"
	"encoding/json"
	"github.com/segmentio/kafka-go"
	"log"
	"radar/domain"
	"time"
)

func (s Store) publish(w *kafka.Writer) error {
	rows, err := s.DB.Query(query + "WHERE state='pendente' AND (sent IS NULL OR sent<now()-interval '30 seconds') ORDER BY sent NULLS FIRST LIMIT 20")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		p, err := scan(rows)
		if err != nil {
			return err
		}
		data, _ := json.Marshal(p.Order)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		err = w.WriteMessages(ctx, kafka.Message{Key: []byte(p.ID), Value: data})
		cancel()
		if err != nil {
			return err
		}
		if _, err = s.DB.Exec("UPDATE payments SET sent=now() WHERE id=$1", p.ID); err != nil {
			return err
		}
	}
	return rows.Err()
}
func (s Store) Start(broker string) {
	w := &kafka.Writer{Addr: kafka.TCP(broker), Topic: "radar.orders", RequiredAcks: kafka.RequireAll, AllowAutoTopicCreation: true}
	go func() {
		for {
			if err := s.publish(w); err != nil {
				log.Print(err)
			}
			time.Sleep(350 * time.Millisecond)
		}
	}()
	r := kafka.NewReader(kafka.ReaderConfig{Brokers: []string{broker}, Topic: "radar.decisions", GroupID: "radar-gateway", MaxWait: time.Second})
	ctx := context.Background()
	go func() {
		for {
			m, err := r.FetchMessage(ctx)
			if err != nil {
				log.Print(err)
				time.Sleep(time.Second)
				continue
			}
			var d domain.Payment
			if json.Unmarshal(m.Value, &d) == nil && d.Score != nil && (d.State == "aprovado" || d.State == "recusado" || d.State == "revisão") {
				for {
					_, err = s.DB.Exec("UPDATE payments SET score=$1,state=$2,reason=$3 WHERE id::text=$4 AND state='pendente'", d.Score, d.State, d.Reason, d.ID)
					if err == nil {
						break
					}
					log.Print(err)
					time.Sleep(time.Second)
				}
			}
			if err = r.CommitMessages(ctx, m); err != nil {
				log.Print(err)
			}
		}
	}()
}
