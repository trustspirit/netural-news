import styles from './SuspenseFallback.module.css';

export function SuspenseFallback() {
  return (
    <div className={styles.wrapper}>
      <div className={styles.spinner} />
    </div>
  );
}
