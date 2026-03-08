import { useNavigate } from 'react-router-dom';
import { Badge, Chip } from 'trust-ui-react';
import { formatRelativeTime } from '../utils/relativeTime';
import styles from './NewsCard.module.css';

export function NewsCard({ article, onClick }) {
  const navigate = useNavigate();
  const { id, title, summary, category, sourceCount, keywords = [], imageUrl, publishedAt } = article;

  const handleImageError = (e) => {
    e.target.style.display = 'none';
    e.target.nextElementSibling?.classList.add(styles.fallbackVisible);
  };

  const handleClick = (e) => {
    if (onClick) {
      onClick(article);
    } else {
      navigate(`/article/${id}`);
    }
  };

  const displayKeywords = keywords.slice(0, 3);

  return (
    <article
      className={`${styles.card} ${styles.default} news-card`}
      onClick={handleClick}
      role="button"
      tabIndex={0}
      onKeyDown={(e) => {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault();
          handleClick(e);
        }
      }}
    >
      <div className={styles.imageWrapper}>
        <img
          src={imageUrl}
          alt=""
          className={styles.image}
          loading="lazy"
          onError={handleImageError}
        />
        <div className={styles.imageFallback} aria-hidden>
          <span className={styles.fallbackIcon}>📰</span>
        </div>
      </div>

      <div className={styles.content}>
        <div className={styles.meta}>
          <Badge variant="secondary" size="sm">
            {category}
          </Badge>
          <span className={styles.time}>{formatRelativeTime(publishedAt)}</span>
        </div>

        <h2 className={styles.title}>{title}</h2>
        {summary && <p className={styles.summary}>{summary}</p>}

        <div className={styles.footer}>
          <span className={styles.sourceCount}>
            {sourceCount}개 소스
          </span>
          {displayKeywords.length > 0 && (
            <div className={styles.keywords}>
              {displayKeywords.map((kw) => (
                <Chip key={kw} variant="info" size="sm">
                  {kw}
                </Chip>
              ))}
            </div>
          )}
        </div>
      </div>
    </article>
  );
}
