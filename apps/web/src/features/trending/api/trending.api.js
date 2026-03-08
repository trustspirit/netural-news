import { apiClient } from '@/shared/api/client';

export function fetchTrending() {
  return apiClient.get('/trending').then((res) => res.data);
}
