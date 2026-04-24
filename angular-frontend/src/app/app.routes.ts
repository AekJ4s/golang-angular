import { Routes } from '@angular/router';
import { authGuard } from './core/guards/auth.guard';

export const routes: Routes = [
  {
    path: '',
    loadComponent: () => import('./features/it02-1/it02-1').then(m => m.It021Component),
  },
  {
    path: 'it02-2',
    loadComponent: () => import('./features/it02-2/it02-2').then(m => m.It022Component),
  },
  {
    path: 'it02-3',
    loadComponent: () => import('./features/it02-3/it02-3').then(m => m.It023Component),
    canActivate: [authGuard],
  },
  {
    path: '**',
    redirectTo: '',
  },
];
