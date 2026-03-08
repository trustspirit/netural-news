import { NewsCard } from './NewsCard';
import { Pagination } from 'trust-ui-react';
import { FeedLoadingSkeleton } from '@/shared/components/LoadingScreen';
import { ErrorFallback } from '@/shared/components/ErrorFallback';
import styles from './NewsList.module.css';

export function NewsList({
  articles = [],
  isLoading,
  error,
  onRetry,
  page = 1,
  totalPages = 1,
  onPageChange,
}) {
  if (isLoading) {
    return <FeedLoadingSkeleton />;
  }

  if (error) {
    return (
      <ErrorFallback
        error={error}
        onRetry={onRetry}
      />
    );
  }

  if (!articles?.length) {
    return (
      <div className={styles.empty}>
        <p>표시할 뉴스가 없습니다.</p>
      </div>
    );
  }

  return (
    <div className={styles.wrapper}>
      <div className={`card-grid ${styles.grid}`}>
        {articles.map((article) => (
          <div key={article.id} className={styles.cardWrapper}>
            <NewsCard article={article} />
          </div>
        ))}
      </div>
      {totalPages > 1 && (
        <div className={styles.pagination}>
          <Pagination
            totalPages={totalPages}
            currentPage={page}
            onPageChange={onPageChange}
          />
        </div>
      )}
    </div>
  );
}
