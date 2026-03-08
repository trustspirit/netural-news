import { Chip } from 'trust-ui-react';
import { useKeywords } from '../hooks/useKeywords';
import { CATEGORIES } from '@/shared/constants';
import styles from './CategoryManager.module.css';

const SELECTABLE_CATEGORIES = CATEGORIES.filter((c) => c.value !== 'all');

export function CategoryManager() {
  const { categories, toggleCategory } = useKeywords();

  return (
    <div className={styles.wrapper}>
      <div className={styles.grid}>
        {SELECTABLE_CATEGORIES.map((cat) => {
          const isActive = categories.includes(cat.value);
          return (
            <button
              key={cat.value}
              type="button"
              className={`${styles.categoryItem} ${isActive ? styles.active : ''}`}
              onClick={() => toggleCategory(cat.value)}
            >
              <span className={styles.label}>{cat.label}</span>
              {isActive && <span className={styles.check}>✓</span>}
            </button>
          );
        })}
      </div>
      {categories.length === 0 && (
        <p className={styles.hint}>
          카테고리를 선택하지 않으면 전체 뉴스가 표시됩니다
        </p>
      )}
    </div>
  );
}
