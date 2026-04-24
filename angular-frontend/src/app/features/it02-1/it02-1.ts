import { ChangeDetectorRef, Component } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { AuthService } from '../../core/services/auth.service';
import { TokenService } from '../../core/services/token.service';
import { LoginRequest } from '../../core/models/auth.model';

@Component({
  selector: 'app-it02-1',
  standalone: true,
  imports: [FormsModule, RouterLink],
  templateUrl: './it02-1.html',
})
export class It021Component {
  username = '';
  password = '';
  errorMessage = '';
  isLoading = false;

  constructor(
    private authService: AuthService,
    private tokenService: TokenService,
    private router: Router,
    private cdr: ChangeDetectorRef
  ) {}

  onLogin(): void {
    this.errorMessage = '';

    if (!this.username || !this.password) {
      this.errorMessage = 'กรุณากรอก Username และ Password';
      return;
    }

    this.isLoading = true;
    const payload: LoginRequest = { username: this.username, password: this.password };

    this.authService.login(payload).subscribe({
      next: (res) => {
        this.isLoading = false;
        if (res.success && res.data) {
          this.tokenService.saveTokens(res.data.access_token, res.data.refresh_token, res.data.username);
          this.router.navigate(['/it02-3']);
        } else {
          this.errorMessage = res.message || 'เข้าสู่ระบบไม่สำเร็จ';
          this.cdr.detectChanges();
        }
      },
      error: (err) => {
        this.isLoading = false;
        this.errorMessage = err.error?.message || 'Username หรือ Password ไม่ถูกต้อง';
        this.cdr.detectChanges();
      }
    });
  }
}
