import { useEffect, useState } from 'react';
import { listConversations } from '../services/chatApi';
import type { Conversation } from '../types/chat';

const fallbackConversations: Conversation[] = [
  { id: 1, type: 'group', title: 'general', unread: 0 }
];

export function useConversations(token: string) {
  const [conversations, setConversations] = useState<Conversation[]>(fallbackConversations);
  const [activeConversationID, setActiveConversationID] = useState(1);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!token) return;
    listConversations(token)
      .then((items) => {
        setConversations(items.length ? items : fallbackConversations);
        setActiveConversationID((current) => items.some((item) => item.id === current) ? current : items[0]?.id ?? 1);
      })
      .catch((err) => setError(String(err)));
  }, [token]);

  return {
    conversations,
    activeConversationID,
    activeConversation: conversations.find((item) => item.id === activeConversationID),
    setActiveConversationID,
    error
  };
}
