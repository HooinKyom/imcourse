import { useState } from 'react';
import { LogIn, UserPlus } from 'lucide-react';
import type { RegisterForm } from '../types/auth';

type Props = {
  onLogin: (username: string, password: string) => void;
  onRegister: (form: RegisterForm) => void;
};

export function AuthPanel({ onLogin, onRegister }: Props) {
  const [username, setUsername] = useState('alice');
  const [password, setPassword] = useState('password');
  const [displayName, setDisplayName] = useState('Alice');

  return (
    <form className="login">
      <input value={username} onChange={(e) => setUsername(e.target.value)} placeholder="username" />
      <input value={displayName} onChange={(e) => setDisplayName(e.target.value)} placeholder="display name" />
      <input value={password} onChange={(e) => setPassword(e.target.value)} placeholder="password" type="password" />
      <div className="split-actions">
        <button type="button" onClick={() => onLogin(username, password)}>
          <LogIn size={18} /> 登录
        </button>
        <button type="button" onClick={() => onRegister({ username, password, displayName })}>
          <UserPlus size={18} /> 注册
        </button>
      </div>
    </form>
  );
}
