import { changePassword, login, logout, refresh } from './auth.js';
import { newJar } from './http-client.js';

export const authApi = Object.freeze({
  newJar,
  login,
  refresh,
  logout,
  changePassword,
});
