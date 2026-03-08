import { useState } from 'react';
import { NewsList } from '@/features/news/components/NewsList';
import { useKeywordNews } from '../hooks/useKeywordNews';
import { NEWS_PER_PAGE } from '@/shared/constants';
import styles from './KeywordNewsList.module.css';

export function KeywordNewsList({ keywords }) {
  const [page, setPage] = useState(1);
  const { data, isLoading, error, refetch } = useKeywordNews({
    keywords,
    page,
    limit: NEWS_PER_PAGE,
  });

  if (!keywords?.length) {
    return (
      <div className={styles.empty}>
        <p>키워드를 추가하면 관련 뉴스를 모아볼 수 있습니다</p>
      </div>
    );
  }

  const articles = data?.articles ?? [];
  const totalPages = data?.totalPages ?? 1;

  return (
    <div className={styles.wrapper}>
      <NewsList
        articles={articles}
        isLoading={isLoading}
        error={error}
        onRetry={refetch}
        page={page}
        totalPages={totalPages}
        onPageChange={setPage}
      />
    </div>
  );
}
