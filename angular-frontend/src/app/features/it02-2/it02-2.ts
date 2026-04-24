import { ChangeDetectorRef, Component } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { Router } from '@angular/router';
import { AuthService } from '../../core/services/auth.service';
import { RegisterRequest } from '../../core/models/auth.model';

@Component({
  selector: 'app-it02-2',
  standalone: true,
  imports: [FormsModule],
  templateUrl: './it02-2.html',
})
export class It022Component {
  username = '';
  password = '';
  confirmPassword = '';
  errorMessage = '';
  successMessage = '';
  isLoading = false;

  constructor(private authService: AuthService, private router: Router, private cdr: ChangeDetectorRef) {}

  get passwordMismatch(): boolean {
    return this.confirmPassword.length > 0 && this.password !== this.confirmPassword;
  }

  onRegister(): void {
    this.errorMessage = '';
    this.successMessage = '';

    if (!this.username || !this.password || !this.confirmPassword) {
      this.errorMessage = 'กรุณากรอกข้อมูลให้ครบทุกช่อง';
      return;
    }

    if (this.username.length < 3) {
      this.errorMessage = 'Username ต้องมีอย่างน้อย 3 ตัวอักษร';
      return;
    }

    if (this.password.length < 6) {
      this.errorMessage = 'Password ต้องมีอย่างน้อย 6 ตัวอักษร';
      return;
    }

    if (this.password !== this.confirmPassword) {
      this.errorMessage = 'Password และ Confirm Password ไม่ตรงกัน';
      return;
    }

    this.isLoading = true;
    const payload: RegisterRequest = {
      username: this.username,
      password: this.password,
      confirm_password: this.confirmPassword,
    };

    this.authService.register(payload).subscribe({
      next: (res) => {
        this.isLoading = false;
        if (res.success) {
          this.router.navigate(['/']);
        } else {
          this.errorMessage = res.message || 'สมัครสมาชิกไม่สำเร็จ';
          this.cdr.detectChanges();
        }
      },
      error: (err) => {
        this.isLoading = false;
        if (err.status === 409) {
          this.errorMessage = 'Username นี้ถูกใช้งานแล้ว';
        } else {
          this.errorMessage = 'เกิดข้อผิดพลาด กรุณาลองใหม่อีกครั้ง';
        }
        this.cdr.detectChanges();
      }
    });
  }

  goBack(): void {
    this.router.navigate(['/']);
  }
}
