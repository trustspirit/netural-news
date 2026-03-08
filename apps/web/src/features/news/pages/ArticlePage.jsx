import { useParams, useNavigate } from 'react-router-dom';
import { Button, Badge, Chip, Expander } from 'trust-ui-react';
import { useArticle } from '../hooks/useNews';
import { ErrorFallback } from '@/shared/components/ErrorFallback';
import { formatRelativeTime } from '../utils/relativeTime';
import styles from './ArticlePage.module.css';

function ArticleSkeleton() {
  return (
    <div className={styles.wrapper}>
      <div className={styles.skeletonBack} />
      <div className={styles.header}>
        <div className={`${styles.skeleton} ${styles.skeletonImage}`} />
        <div className={styles.skeletonMeta}>
          <div className={`${styles.skeleton} ${styles.skeletonBadge}`} />
          <div className={`${styles.skeleton} ${styles.skeletonDate}`} />
        </div>
        <div className={`${styles.skeleton} ${styles.skeletonTitle}`} />
        <div className={`${styles.skeleton} ${styles.skeletonTitleLine2}`} />
      </div>
      <div className={styles.skeletonBody}>
        <div className={`${styles.skeleton} ${styles.skeletonLine}`} />
        <div className={`${styles.skeleton} ${styles.skeletonLine}`} />
        <div className={`${styles.skeleton} ${styles.skeletonLineShort}`} />
        <div className={`${styles.skeleton} ${styles.skeletonLine}`} style={{ marginTop: '1rem' }} />
        <div className={`${styles.skeleton} ${styles.skeletonLine}`} />
        <div className={`${styles.skeleton} ${styles.skeletonLineShort}`} />
      </div>
    </div>
  );
}

export function ArticlePage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const { data: article, isLoading, error, refetch } = useArticle(id);

  if (isLoading) {
    return <ArticleSkeleton />;
  }

  if (error || !article) {
    return (
      <ErrorFallback
        error={error}
        onRetry={refetch}
      />
    );
  }

  const { title, content, sources = [], category, sourceCount, keywords = [], imageUrl, publishedAt } = article;

  return (
    <article className={styles.wrapper}>
      <Button
        variant="ghost"
        size="sm"
        onClick={() => navigate(-1)}
        className={styles.backButton}
      >
        ← 뒤로
      </Button>

      <header className={styles.header}>
        {imageUrl && (
          <div className={styles.imageWrapper}>
            <img src={imageUrl} alt="" className={styles.heroImage} />
          </div>
        )}
        <div className={styles.meta}>
          <Badge variant="secondary" size="sm">
            {category}
          </Badge>
          <span className={styles.date}>{formatRelativeTime(publishedAt)}</span>
          <span className={styles.sources}>{sourceCount}개 소스</span>
        </div>
        <h1 className={styles.title}>{title}</h1>
      </header>

      <div
        className={styles.content}
        dangerouslySetInnerHTML={{ __html: content || '' }}
      />

      {keywords?.length > 0 && (
        <section className={styles.keywordsSection}>
          <h3 className={styles.sectionTitle}>관련 키워드</h3>
          <div className={styles.keywords}>
            {keywords.map((kw) => (
              <Chip key={kw} variant="info">
                {kw}
              </Chip>
            ))}
          </div>
        </section>
      )}

      {sources?.length > 0 && (
        <section className={styles.sourcesSection}>
          <Expander type="single" collapsible>
            <Expander.Item value="sources">
              <Expander.Trigger>출처 보기 ({sources.length}개)</Expander.Trigger>
              <Expander.Content>
                <ul className={styles.sourceList}>
                  {sources.map((source, idx) => (
                    <li key={idx}>
                      <a
                        href={source.url}
                        target="_blank"
                        rel="noopener noreferrer"
                        className={styles.sourceLink}
                      >
                        {source.name || source.title || source.url}
                      </a>
                    </li>
                  ))}
                </ul>
              </Expander.Content>
            </Expander.Item>
          </Expander>
        </section>
      )}
    </article>
  );
}
