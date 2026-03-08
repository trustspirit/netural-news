import { useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { Tabs } from 'trust-ui-react';
import { TrendingKeywords } from '@/features/trending/components/TrendingKeywords';
import { NewsList } from '../components/NewsList';
import { useLatestNews, useSearchNews } from '../hooks/useNews';
import { useKeywords } from '@/features/keywords/hooks/useKeywords';
import { CATEGORIES, NEWS_PER_PAGE } from '@/shared/constants';
import styles from './HomePage.module.css';

const DAYS = ['일요일', '월요일', '화요일', '수요일', '목요일', '금요일', '토요일'];

function formatKoreanDate(date) {
  const year = date.getFullYear();
  const month = date.getMonth() + 1;
  const day = date.getDate();
  const dayName = DAYS[date.getDay()];
  return `${year}년 ${month}월 ${day}일 ${dayName}`;
}

export function HomePage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const queryFromUrl = searchParams.get('q') ?? '';
  const [page, setPage] = useState(1);
  const { categories } = useKeywords();

  const hasCategories = categories.length > 0;
  const [activeCategory, setActiveCategory] = useState('all');

  const isSearchMode = !!queryFromUrl.trim();

  const latestQuery = useLatestNews({
    page,
    limit: NEWS_PER_PAGE,
    category: activeCategory,
    enabled: !isSearchMode,
  });

  const searchQuery = useSearchNews({
    query: queryFromUrl,
    page,
    limit: NEWS_PER_PAGE,
    enabled: isSearchMode,
  });

  const activeQuery = isSearchMode ? searchQuery : latestQuery;
  const { data, isLoading, error, refetch } = activeQuery;

  const articles = data?.articles ?? [];
  const totalPages = data?.totalPages ?? 1;

  const handleCategoryChange = (value) => {
    setActiveCategory(value);
    setPage(1);
    setSearchParams({});
  };

  const userTabs = [
    { value: 'all', label: '전체' },
    ...categories.map((c) => {
      const match = CATEGORIES.find((cat) => cat.value === c);
      return { value: c, label: match?.label ?? c };
    }),
  ];

  return (
    <div className={styles.wrapper}>
      <div className={styles.main}>
        <header className={styles.hero}>
          <p className={styles.date}>{formatKoreanDate(new Date())}</p>
          <h1 className={styles.heading}>오늘의 뉴스</h1>
          <p className={styles.subtitle}>
            다양한 출처를 종합해 균형 잡힌 시각으로 전해드립니다
          </p>
        </header>

        {isSearchMode && (
          <div className={styles.searchHeader}>
            <span className={styles.searchLabel}>
              &ldquo;{queryFromUrl}&rdquo; 검색 결과
            </span>
            <button
              type="button"
              className={styles.clearSearch}
              onClick={() => setSearchParams({})}
            >
              검색 취소
            </button>
          </div>
        )}

        {!isSearchMode && hasCategories && (
          <div className={styles.categoryTabs}>
            <Tabs
              defaultValue="all"
              variant="pill"
              onChange={handleCategoryChange}
            >
              <Tabs.List>
                {userTabs.map((tab) => (
                  <Tabs.Trigger key={tab.value} value={tab.value}>
                    {tab.label}
                  </Tabs.Trigger>
                ))}
              </Tabs.List>
            </Tabs>
          </div>
        )}

        <section className={styles.feed}>
          <NewsList
            articles={articles}
            isLoading={isLoading}
            error={error}
            onRetry={refetch}
            page={page}
            totalPages={totalPages}
            onPageChange={setPage}
          />
        </section>
      </div>

      <aside className={styles.sidebar}>
        <TrendingKeywords />
      </aside>
    </div>
  );
}
