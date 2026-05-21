import { useState } from 'react';
import { Send } from 'lucide-react';

type Props = {
  disabled: boolean;
  onSend: (body: string) => Promise<void>;
};

export function MessageComposer({ disabled, onSend }: Props) {
  const [draft, setDraft] = useState('');

  async function submit(event: React.FormEvent) {
    event.preventDefault();
    if (!draft.trim() || disabled) return;
    await onSend(draft);
    setDraft('');
  }

  return (
    <form className="composer" onSubmit={submit}>
      <input value={draft} onChange={(e) => setDraft(e.target.value)} placeholder="输入消息" disabled={disabled} />
      <button type="submit" disabled={disabled}><Send size={18} /> 发送</button>
    </form>
  );
}
