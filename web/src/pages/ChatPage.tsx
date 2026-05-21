import { MessageSquare, RefreshCw } from 'lucide-react';
import { AuthPanel } from '../components/AuthPanel';
import { ConversationList } from '../components/ConversationList';
import { MessageComposer } from '../components/MessageComposer';
import { MessageList } from '../components/MessageList';
import { StatusStrip } from '../components/StatusStrip';
import { useAuth } from '../hooks/useAuth';
import { useConversations } from '../hooks/useConversations';
import { useMessages } from '../hooks/useMessages';

export function ChatPage() {
  const auth = useAuth();
  const conversations = useConversations(auth.token);
  const messages = useMessages(auth.token, conversations.activeConversationID);

  const error = auth.error || conversations.error || messages.error;

  return (
    <main className="shell">
      <aside className="sidebar">
        <div className="brand">
          <MessageSquare size={24} />
          <span>IM Course Lab</span>
        </div>

        <AuthPanel onLogin={auth.login} onRegister={auth.register} />

        <ConversationList
          conversations={conversations.conversations}
          activeConversationID={conversations.activeConversationID}
          onSelect={conversations.setActiveConversationID}
        />

        <div className="meta">
          <span>Conversation #{conversations.activeConversationID}</span>
          <span>Cursor {messages.lastSequence}</span>
          <span>Status {messages.connectionState}</span>
        </div>
      </aside>

      <section className="chat">
        <header>
          <div>
            <h1>{conversations.activeConversation?.title ?? 'general'}</h1>
            <p>消息写入、离线同步、WebSocket 投递和回执都通过这个工作台验证。</p>
          </div>
          <button className="icon-button" onClick={messages.refreshAfterCursor} type="button">
            <RefreshCw size={18} />
          </button>
        </header>

        <StatusStrip authenticated={Boolean(auth.token)} cursor={messages.lastSequence} connectionState={messages.connectionState} />

        {error && <div className="error">{error}</div>}

        <MessageList messages={messages.messages} />

        <MessageComposer disabled={!auth.token} onSend={messages.send} />
      </section>
    </main>
  );
}
