import type { Message } from '../types/chat';

type Props = {
  messages: Message[];
};

export function MessageList({ messages }: Props) {
  return (
    <div className="messages">
      {messages.map((message) => (
        <article className="message" key={`${message.conversationID}-${message.sequence}`}>
          <strong>User {message.senderID}</strong>
          <p>{message.body}</p>
          <time>{message.kind} · #{message.sequence}</time>
        </article>
      ))}
    </div>
  );
}
