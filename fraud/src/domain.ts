export type Order = { id: string; cents: number; device: "novo" | "conhecido" };
export function evaluate({ id, cents, device }: Order) {
  if (
    !id ||
    !Number.isInteger(cents) ||
    cents <= 0 ||
    cents > 10000000 ||
    !["novo", "conhecido"].includes(device)
  )
    throw Error("Ordem inválida");
  const score = (cents >= 100000 ? 55 : 0) + (device === "novo" ? 45 : 0);
  const state = score === 100 ? "recusado" : score ? "revisão" : "aprovado";
  const reason =
    score === 100
      ? "Valor alto em dispositivo novo"
      : score === 55
        ? "Valor alto"
        : score === 45
          ? "Dispositivo novo"
          : "Dispositivo conhecido e valor abaixo do limite";
  return { id, score, state, reason };
}
export type Decision = ReturnType<typeof evaluate>;
