import { useEffect, useMemo, useState } from 'react';
import { connectMessages, listMessages, sendMessage } from '../services/chatApi';
import type { Message } from '../types/chat';

export function useMessages(token: string, conversationID: number) {
  const [messages, setMessages] = useState<Message[]>([]);
  const [connectionState, setConnectionState] = useState<'offline' | 'polling' | 'realtime'>('offline');
  const [error, setError] = useState('');

  const lastSequence = useMemo(() => messages.at(-1)?.sequence ?? 0, [messages]);

  useEffect(() => {
    if (!token) {
      setConnectionState('offline');
      return;
    }
    setConnectionState('polling');
    listMessages(token, conversationID)
      .then((page) => setMessages(page.messages))
      .catch((err) => setError(String(err)));
    return connectMessages(token, conversationID, (message) => {
      setMessages((current) => current.some((item) => item.sequence === message.sequence) ? current : [...current, message]);
      setConnectionState('realtime');
    });
  }, [token, conversationID]);

  async function send(body: string) {
    if (!token || !body.trim()) return;
    setError('');
    try {
      const message = await sendMessage(token, conversationID, body.trim());
      setMessages((current) => [...current, message]);
    } catch (err) {
      setError(String(err));
    }
  }

  async function refreshAfterCursor() {
    if (!token) return;
    try {
      const page = await listMessages(token, conversationID, lastSequence);
      setMessages((current) => [...current, ...page.messages]);
    } catch (err) {
      setError(String(err));
    }
  }

  return {
    messages,
    lastSequence,
    connectionState,
    error,
    send,
    refreshAfterCursor
  };
}
