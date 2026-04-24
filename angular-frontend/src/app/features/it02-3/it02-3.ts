import { Component, OnInit } from '@angular/core';
import { Router } from '@angular/router';
import { TokenService } from '../../core/services/token.service';

@Component({
  selector: 'app-it02-3',
  standalone: true,
  imports: [],
  templateUrl: './it02-3.html',
})
export class It023Component implements OnInit {
  username = '';

  constructor(private tokenService: TokenService, private router: Router) {}

  ngOnInit(): void {
    this.username = this.tokenService.getUsername() ?? '';
  }

  onLogout(): void {
    this.tokenService.clear();
    this.router.navigate(['/']);
  }
}
