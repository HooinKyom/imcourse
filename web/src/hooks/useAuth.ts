import { useState } from 'react';
import * as authApi from '../services/authApi';
import type { RegisterForm, Session } from '../types/auth';

export function useAuth() {
  const [session, setSession] = useState<Session | null>(null);
  const [error, setError] = useState('');

  async function login(username: string, password: string) {
    setError('');
    try {
      const token = await authApi.login(username, password);
      setSession({ token, username });
    } catch (err) {
      setError(String(err));
    }
  }

  async function register(form: RegisterForm) {
    setError('');
    try {
      await authApi.register(form.username, form.password, form.displayName);
      setError('注册已提交。完成后端 register 后这里会返回真实结果。');
    } catch (err) {
      setError(String(err));
    }
  }

  return {
    session,
    token: session?.token ?? '',
    username: session?.username ?? '',
    error,
    login,
    register
  };
}
