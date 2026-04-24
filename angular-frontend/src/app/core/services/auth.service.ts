import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { timeout } from 'rxjs/operators';
import { ApiResponse, LoginRequest, LoginResponse, RegisterRequest } from '../models/auth.model';

const REQUEST_TIMEOUT_MS = 10000; // 10 วินาที

@Injectable({ providedIn: 'root' })
export class AuthService {
  private readonly BASE_URL = '/api/v1/auth';

  constructor(private http: HttpClient) {}

  register(payload: RegisterRequest): Observable<ApiResponse> {
    return this.http.post<ApiResponse>(`${this.BASE_URL}/register`, payload).pipe(
      timeout(REQUEST_TIMEOUT_MS)
    );
  }

  login(payload: LoginRequest): Observable<ApiResponse<LoginResponse>> {
    return this.http.post<ApiResponse<LoginResponse>>(`${this.BASE_URL}/login`, payload).pipe(
      timeout(REQUEST_TIMEOUT_MS)
    );
  }
}
