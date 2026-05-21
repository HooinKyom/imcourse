export type Session = {
  token: string;
  username: string;
};

export type Credentials = {
  username: string;
  password: string;
};

export type RegisterForm = Credentials & {
  displayName: string;
};
