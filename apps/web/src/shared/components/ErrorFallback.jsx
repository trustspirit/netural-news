import { Button } from 'trust-ui-react';
import styles from './ErrorFallback.module.css';

export function ErrorFallback({ error, onRetry }) {
  return (
    <div className={styles.wrapper}>
      <div className={styles.content}>
        <h2 className={styles.title}>오류가 발생했습니다</h2>
        <p className={styles.message}>
          {error?.message || '예기치 않은 오류가 발생했습니다. 다시 시도해 주세요.'}
        </p>
        {onRetry && (
          <Button variant="primary" onClick={onRetry}>
            다시 시도
          </Button>
        )}
      </div>
    </div>
  );
}
