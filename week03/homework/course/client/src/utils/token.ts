const TOKEN_KEY = 'learning_platform_token';

/** 存储Token */
export const setToken = (token: string): void => {
  localStorage.setItem(TOKEN_KEY, token);
};

/** 获取Token */
export const getToken = (): string | null => {
  return localStorage.getItem(TOKEN_KEY);
};

/** 清除Token */
export const clearToken = (): void => {
  localStorage.removeItem(TOKEN_KEY);
};