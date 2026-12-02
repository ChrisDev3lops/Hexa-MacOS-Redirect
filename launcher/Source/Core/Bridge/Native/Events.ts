type Handler = (Payload: unknown) => void;

const Handlers = new Map<string, Set<Handler>>();

export function EmitLocal(Event: string, Payload: unknown): void {
  Handlers.get(Event)?.forEach((Listener) => Listener(Payload));
}

export function ListenLocal(Event: string, Listener: Handler): () => void {
  if (!Handlers.has(Event)) Handlers.set(Event, new Set());
  Handlers.get(Event)!.add(Listener);
  return () => Handlers.get(Event)?.delete(Listener);
}
