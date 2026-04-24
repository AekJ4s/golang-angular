export interface LoginRequest {
  username: string;
  password: string;
}

export interface RegisterRequest {
  username: string;
  password: string;
  confirm_password: string;
}

export interface LoginResponse {
  access_token: string;
  refresh_token: string;
  username: string;
}

export interface ApiResponse<T = null> {
  success: boolean;
  message: string;
  data?: T;
}
