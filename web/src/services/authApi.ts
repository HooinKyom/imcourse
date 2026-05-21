import { request } from './http';

export async function register(username: string, password: string, displayName: string): Promise<void> {
  void username;
  void password;
  void displayName;
  void request;
  // TODO(course): POST /api/v1/users.
  throw new Error('TODO(course): connect register to backend');
}

export async function login(username: string, password: string): Promise<string> {
  void username;
  void password;
  // TODO(course): POST /api/v1/sessions and return accessToken.
  throw new Error('TODO(course): connect login to backend');
}
