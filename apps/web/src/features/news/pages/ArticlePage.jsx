import { useParams, useNavigate } from 'react-router-dom';
import { useMemo } from 'react';
import { Button, Badge, Expander } from 'trust-ui-react';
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

  const vocabulary = article?.vocabulary ?? [];
  const content = article?.content ?? '';
  const hasVocab = vocabulary.length > 0;

  const enrichedContent = useMemo(() => {
    if (!content || !hasVocab) return content;
    let html = content;
    for (const v of vocabulary) {
      const escaped = v.word.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
      const re = new RegExp(`\\b(${escaped})\\b`, 'i');
      html = html.replace(re, (match) =>
        `<span class="${styles.vocabWord}" data-translation="${v.translation.replace(/"/g, '&quot;')}" data-explanation="${v.explanation.replace(/"/g, '&quot;')}">${match}</span>`
      );
    }
    return html;
  }, [content, vocabulary, hasVocab]);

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

  const { title, sources = [], category, sourceCount, keywords = [], imageUrl, publishedAt } = article;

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
          {hasVocab && (
            <span className={styles.vocabBadge}>EN 단어 학습</span>
          )}
        </div>
        <h1 className={styles.title}>{title}</h1>
      </header>

      <div
        className={styles.content}
        dangerouslySetInnerHTML={{ __html: enrichedContent }}
      />

      {hasVocab && (
        <section className={styles.vocabSection}>
          <h3 className={styles.sectionTitle}>주요 영어 단어</h3>
          <div className={styles.vocabGrid}>
            {vocabulary.map((v) => (
              <div key={v.word} className={styles.vocabCard}>
                <span className={styles.vocabCardWord}>{v.word}</span>
                <span className={styles.vocabCardTranslation}>{v.translation}</span>
                <span className={styles.vocabCardExplanation}>{v.explanation}</span>
              </div>
            ))}
          </div>
        </section>
      )}

      {keywords?.length > 0 && (
        <section className={styles.keywordsSection}>
          <h3 className={styles.sectionTitle}>관련 키워드</h3>
          <div className={styles.keywords}>
            {keywords.map((kw) => (
              <Badge key={kw} variant="info">
                {kw}
              </Badge>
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
