import { Hash } from 'lucide-react';
import type { Conversation } from '../types/chat';

type Props = {
  conversations: Conversation[];
  activeConversationID: number;
  onSelect: (conversationID: number) => void;
};

export function ConversationList({ conversations, activeConversationID, onSelect }: Props) {
  return (
    <nav className="conversation-list">
      {conversations.map((item) => (
        <button
          className={item.id === activeConversationID ? 'active' : ''}
          key={item.id}
          onClick={() => onSelect(item.id)}
          type="button"
        >
          <Hash size={16} />
          <span>{item.title}</span>
          {item.unread > 0 && <b>{item.unread}</b>}
        </button>
      ))}
    </nav>
  );
}
