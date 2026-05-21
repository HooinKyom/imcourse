export type MessageKind = 'text' | 'image' | 'system' | 'custom';

export type Message = {
  id: number;
  conversationID: number;
  senderID: number;
  clientMessageID: string;
  sequence: number;
  kind: MessageKind;
  body: string;
  bodyJSON?: Record<string, unknown>;
  createdAt: string;
};

export type Conversation = {
  id: number;
  type: 'direct' | 'group';
  title: string;
  unread: number;
};

export type MessagePage = {
  messages: Message[];
  nextSequence: number;
  hasMore: boolean;
};
