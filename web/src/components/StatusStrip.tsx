import { Activity } from 'lucide-react';

type Props = {
  authenticated: boolean;
  cursor: number;
  connectionState: string;
};

export function StatusStrip({ authenticated, cursor, connectionState }: Props) {
  return (
    <section className="status-strip">
      <div><Activity size={16} /> Auth {authenticated ? 'ready' : 'pending'}</div>
      <div>Sync cursor {cursor}</div>
      <div>Realtime {connectionState}</div>
    </section>
  );
}
