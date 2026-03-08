import { useNavigate } from 'react-router-dom';
import { Chip } from 'trust-ui-react';
import { useTrending } from '../hooks/useTrending';
import styles from './TrendingKeywords.module.css';

function TrendIndicator({ trend }) {
  if (trend === 'up') return <span className={styles.trendUp}>↑</span>;
  if (trend === 'down') return <span className={styles.trendDown}>↓</span>;
  return <span className={styles.trendStable}>→</span>;
}

export function TrendingKeywords() {
  const navigate = useNavigate();
  const { data: keywords = [], isLoading, error } = useTrending();

  const handleKeywordClick = (keyword) => {
    navigate(`/?q=${encodeURIComponent(keyword)}`);
  };

  if (isLoading) {
    return (
      <div className={styles.wrapper}>
        <h3 className={styles.title}>🔥 트렌딩 키워드</h3>
        <div className={styles.skeleton}>
          {[1, 2, 3, 4, 5, 6].map((i) => (
            <div key={i} className={styles.skeletonItem} />
          ))}
        </div>
      </div>
    );
  }

  if (error || !keywords?.length) {
    return (
      <div className={styles.wrapper}>
        <h3 className={styles.title}>🔥 트렌딩 키워드</h3>
        <p className={styles.empty}>트렌딩 키워드를 불러올 수 없습니다.</p>
      </div>
    );
  }

  return (
    <div className={styles.wrapper}>
      <h3 className={styles.title}>🔥 트렌딩 키워드</h3>
      <div className={styles.list}>
        {keywords.map((item) => (
          <button
            key={item.keyword}
            type="button"
            className={styles.keywordItem}
            onClick={() => handleKeywordClick(item.keyword)}
          >
            <Chip variant="secondary" size="sm">
              {item.keyword}
            </Chip>
            <span className={styles.count}>{item.count}</span>
            <TrendIndicator trend={item.trend} />
          </button>
        ))}
      </div>
    </div>
  );
}
