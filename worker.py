import time
import os
import logging
from kafka import KafkaProducer, KafkaConsumer
from kafka.errors import KafkaError
from orders import pending, settle, sent

broker = os.getenv("BROKER", "127.0.0.1:9092")
topic = "radar.orders.v1"


def run():
    producer = KafkaProducer(bootstrap_servers=broker, acks="all")
    consumer = KafkaConsumer(
        topic,
        bootstrap_servers=broker,
        group_id="radar-risk-v1",
        auto_offset_reset="earliest",
        enable_auto_commit=False,
    )
    try:
        while True:
            now = int(time.time())
            for key in pending(now):
                producer.send(topic, value=key.encode(), key=key.encode()).get(
                    timeout=10
                )
                sent(key, now)
            records = consumer.poll(timeout_ms=400)
            for batch in records.values():
                for event in batch:
                    if settle(event.value.decode()):
                        print("Análise concluída", event.offset)
            if records:
                consumer.commit()
    finally:
        consumer.close()
        producer.close()


if __name__ == "__main__":
    while True:
        try:
            run()
        except KafkaError:
            logging.exception("Falha de comunicação com Kafka")
            time.sleep(4)
