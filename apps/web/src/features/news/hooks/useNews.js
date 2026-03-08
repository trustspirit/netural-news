import { useQuery, keepPreviousData } from '@tanstack/react-query';
import {
  fetchLatestNews,
  fetchArticleById,
  searchNews,
  fetchNewsByKeywords,
} from '../api/news.api';
import { NEWS_PER_PAGE } from '@/shared/constants';

export function useLatestNews({ page = 1, limit = NEWS_PER_PAGE, category = 'all', enabled = true }) {
  return useQuery({
    queryKey: ['news', 'latest', page, limit, category],
    queryFn: () => fetchLatestNews({ page, limit, category }),
    placeholderData: keepPreviousData,
    enabled,
  });
}

export function useArticle(id) {
  return useQuery({
    queryKey: ['news', 'article', id],
    queryFn: async () => {
      const data = await fetchArticleById(id);
      return data.article ?? data;
    },
    enabled: !!id,
  });
}

export function useSearchNews({ query, page = 1, limit = NEWS_PER_PAGE, enabled = true }) {
  return useQuery({
    queryKey: ['news', 'search', query, page, limit],
    queryFn: () => searchNews({ query, page, limit }),
    enabled: enabled && !!query?.trim(),
    placeholderData: keepPreviousData,
  });
}

export function useKeywordNews({ keywords, page = 1, limit = NEWS_PER_PAGE }) {
  return useQuery({
    queryKey: ['news', 'by-keywords', keywords, page, limit],
    queryFn: () => fetchNewsByKeywords({ keywords, page, limit }),
    enabled: Array.isArray(keywords) && keywords.length > 0,
    placeholderData: keepPreviousData,
  });
}
