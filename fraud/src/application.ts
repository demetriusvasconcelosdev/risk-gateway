import { Order, Decision, evaluate } from "./domain";
export interface Decisions {
  recordOnce(d: Decision): Promise<Decision>;
}
export class Analyze {
  constructor(private readonly repository: Decisions) {}
  execute(order: Order) {
    return this.repository.recordOnce(evaluate(order));
  }
}
