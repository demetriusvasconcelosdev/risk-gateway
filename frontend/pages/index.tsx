import { useEffect, useState } from "react";
import { money, request } from "../api";
type Payment = {
  id: string;
  device: string;
  cents: number;
  state: string;
  reason: string;
  score: number | null;
};
export default function Dashboard() {
  const [items, setItems] = useState<Payment[]>([]),
    [error, fail] = useState(""),
    [busy, lock] = useState(false);
  async function refresh() {
    try {
      setItems(await request<Payment[]>("/payments"));
    } catch (e) {
      fail(String(e));
    }
  }
  useEffect(() => {
    refresh();
    const id = setInterval(refresh, 900);
    return () => clearInterval(id);
  }, []);
  async function commit(path: string, input: unknown) {
    lock(true);
    fail("");
    try {
      await request(path, input);
      await refresh();
    } catch (e) {
      fail(String(e));
    } finally {
      lock(false);
    }
  }
  return (
    <main>
      <nav>
        <strong>◈ radar</strong>
        <a href="/docs">Swagger UI ↗</a>
      </nav>
      <header>
        <div>
          <small>Gateway / Sandbox</small>
          <h1>Análise de pagamentos</h1>
          <p>Simule autorizações e acompanhe cada decisão do motor de risco.</p>
        </div>
      </header>
      <div className="grid">
        <div className="stack">
          <form
            onSubmit={(e) => {
              e.preventDefault();
              const data = new FormData(e.currentTarget);
              commit("/payments", {
                id: crypto.randomUUID(),
                cents: Math.round(Number(data.get("value")) * 100),
                device: data.get("device"),
              });
            }}
          >
            <h2>Solicitar autorização</h2>
            <label>
              Valor em reais
              <input
                type="number"
                id="value"
                name="value"
                required
                min=".01"
                max="100000"
                step=".01"
                defaultValue="150"
              />
            </label>
            <label>
              Dispositivo
              <select name="device" id="device">
                <option value="conhecido">Conhecido</option>
                <option value="novo">Novo</option>
              </select>
            </label>
            <button disabled={busy}>Enviar para análise</button>
          </form>
          <aside>
            <small>Política local</small>
            <p>
              Valor a partir de R$ 1.000 · +55
              <br />
              Dispositivo novo · +45
            </p>
          </aside>
        </div>
        <section>
          <h2>Decisões recentes</h2>
          <div id="list">
            {!items.length && (
              <article>Envie o primeiro pedido para começar.</article>
            )}
            {items.map((x) => (
              <div key={x.id}>
                <article>
                  <div>
                    <small>
                      {x.id.slice(0, 8)} · {x.device}
                    </small>
                    <h3>{money(x.cents)}</h3>
                    <p>{x.reason || "Aguardando consumidor Kafka"}</p>
                  </div>
                  <div>
                    <b className={x.state}>{x.state}</b>
                    <p>{x.score ?? "–"} / 100</p>
                  </div>
                </article>
                {x.state === "revisão" && (
                  <div className="row">
                    {["aprovado", "recusado"].map((decision, i) => (
                      <button
                        disabled={busy}
                        key={decision}
                        value={decision}
                        className={i ? "alt" : ""}
                        onClick={() =>
                          commit("/payments/" + x.id + "/review", { decision })
                        }
                      >
                        {i ? "Recusar" : "Aprovar"}
                      </button>
                    ))}
                  </div>
                )}
              </div>
            ))}
          </div>
        </section>
      </div>
      <footer>Somente dados fictícios · Sem cobrança real</footer>
      <div id="problem" role="alert">
        {error}
      </div>
    </main>
  );
}
