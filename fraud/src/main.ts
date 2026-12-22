import "reflect-metadata";
import { Module, Injectable } from "@nestjs/common";
import { NestFactory } from "@nestjs/core";
import { PrismaClient } from "@prisma/client";
import { Kafka } from "kafkajs";
import { Analyze, Decisions } from "./application";
import { Decision } from "./domain";
@Injectable()
class PrismaDecisions implements Decisions {
  private db = new PrismaClient();
  async recordOnce(d: Decision) {
    return this.db.decision.upsert({
      where: { id: d.id },
      create: d,
      update: {},
    });
  }
}
@Module({
  providers: [
    PrismaDecisions,
    {
      provide: Analyze,
      inject: [PrismaDecisions],
      useFactory: (repo: Decisions) => new Analyze(repo),
    },
  ],
})
class RiskModule {}
async function boot() {
  const app = await NestFactory.createApplicationContext(RiskModule);
  const useCase = app.get(Analyze);
  const broker = new Kafka({ clientId: "radar", brokers: ["127.0.0.1:9092"] });
  const admin = broker.admin();
  await admin.connect();
  await admin.createTopics({
    topics: ["radar.orders", "radar.decisions"].map((topic) => ({
      topic,
      numPartitions: 1,
      replicationFactor: 1,
    })),
  });
  await admin.disconnect();
  const producer = broker.producer(),
    consumer = broker.consumer({ groupId: "radar-risk" });
  await producer.connect();
  await consumer.connect();
  await consumer.subscribe({ topic: "radar.orders", fromBeginning: true });
  await consumer.run({
    eachMessage: async ({ message }) => {
      const decision = await useCase.execute(
        JSON.parse(message.value!.toString()),
      );
      await producer.send({
        topic: "radar.decisions",
        messages: [{ key: decision.id, value: JSON.stringify(decision) }],
      });
    },
  });
}
boot().catch((e) => {
  console.error(e);
  process.exit(1);
});
