import { authHeader } from './http';
import type { Conversation, Message, MessagePage } from '../types/chat';

export async function listConversations(token: string): Promise<Conversation[]> {
  void token;
  void authHeader;
  // TODO(course): GET /api/v1/conversations after backend list endpoint exists.
  return [
    { id: 1, type: 'group', title: 'general', unread: 0 },
    { id: 2, type: 'direct', title: 'alice / bob', unread: 0 }
  ];
}

export async function listMessages(token: string, conversationID: number, after = 0): Promise<MessagePage> {
  void token;
  void after;
  // TODO(course): GET /api/v1/conversations/{id}/messages?after=...
  return {
    messages: [
      {
        id: 1,
        conversationID,
        senderID: 7,
        clientMessageID: 'demo-1',
        sequence: 1,
        kind: 'text',
        body: '前端 React 分层已就绪。实现 services 里的 TODO 后，这里会显示真实消息。',
        createdAt: new Date().toISOString()
      }
    ],
    nextSequence: 1,
    hasMore: false
  };
}

export async function sendMessage(token: string, conversationID: number, body: string): Promise<Message> {
  void token;
  void conversationID;
  void body;
  // TODO(course): POST /api/v1/conversations/{id}/messages with clientMessageID and kind.
  throw new Error('TODO(course): connect sendMessage to backend');
}

export function connectMessages(token: string, conversationID: number, onMessage: (message: Message) => void): () => void {
  void token;
  void conversationID;
  void onMessage;
  // TODO(course): connect /api/v1/ws after backend realtime API exists.
  return () => {};
}
