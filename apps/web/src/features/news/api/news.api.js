import { apiClient } from '@/shared/api/client';

export function fetchLatestNews({ page = 1, limit = 10, category = 'all' }) {
  return apiClient
    .get('/news/latest', { params: { page, limit, category } })
    .then((res) => res.data);
}

export function fetchArticleById(id) {
  return apiClient.get(`/news/${id}`).then((res) => res.data);
}

export function searchNews({ query, page = 1, limit = 10 }) {
  return apiClient
    .get('/news/search', { params: { q: query, page, limit } })
    .then((res) => res.data);
}

export function fetchNewsByKeywords({ keywords, page = 1, limit = 10 }) {
  const keywordsParam = Array.isArray(keywords) ? keywords.join(',') : keywords;
  return apiClient
    .get('/news/by-keywords', { params: { keywords: keywordsParam, page, limit } })
    .then((res) => res.data);
}
