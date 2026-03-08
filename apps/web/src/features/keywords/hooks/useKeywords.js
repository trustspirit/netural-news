import { useCallback } from 'react';
import { useLocalStorage } from '@/shared/hooks/useLocalStorage';
import { STORAGE_KEYS } from '@/shared/constants';

const MAX_KEYWORDS = 20;
const MAX_KEYWORD_LENGTH = 30;

export function useKeywords() {
  const [keywords, setKeywords] = useLocalStorage(STORAGE_KEYS.KEYWORDS, []);
  const [categories, setCategories] = useLocalStorage(STORAGE_KEYS.CATEGORIES, []);

  const addKeyword = useCallback((keyword) => {
    const trimmed = String(keyword).trim();
    if (!trimmed || trimmed.length > MAX_KEYWORD_LENGTH) return false;
    setKeywords((prev) => {
      const normalized = prev.map((k) => String(k).trim().toLowerCase());
      if (normalized.includes(trimmed.toLowerCase())) return prev;
      if (prev.length >= MAX_KEYWORDS) return prev;
      return [...prev, trimmed];
    });
    return true;
  }, [setKeywords]);

  const removeKeyword = useCallback((keyword) => {
    setKeywords((prev) =>
      prev.filter((k) => String(k).toLowerCase() !== String(keyword).toLowerCase())
    );
  }, [setKeywords]);

  const hasKeyword = useCallback((keyword) => {
    return keywords.some(
      (k) => String(k).toLowerCase() === String(keyword).toLowerCase()
    );
  }, [keywords]);

  const toggleCategory = useCallback((categoryValue) => {
    setCategories((prev) => {
      if (prev.includes(categoryValue)) {
        return prev.filter((c) => c !== categoryValue);
      }
      return [...prev, categoryValue];
    });
  }, [setCategories]);

  return {
    keywords: Array.isArray(keywords) ? keywords : [],
    categories: Array.isArray(categories) ? categories : [],
    addKeyword,
    removeKeyword,
    hasKeyword,
    toggleCategory,
    maxKeywords: MAX_KEYWORDS,
    maxKeywordLength: MAX_KEYWORD_LENGTH,
  };
}
