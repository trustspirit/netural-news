import { useQuery } from '@tanstack/react-query';
import { fetchTrending } from '../api/trending.api';

const FIVE_MINUTES = 5 * 60 * 1000;

export function useTrending() {
  return useQuery({
    queryKey: ['trending'],
    queryFn: () => fetchTrending().then((data) => data.keywords ?? data),
    staleTime: FIVE_MINUTES,
    refetchInterval: FIVE_MINUTES,
  });
}
