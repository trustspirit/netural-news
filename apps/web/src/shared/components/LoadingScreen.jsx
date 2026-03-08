import styles from './LoadingScreen.module.css';

function SkeletonCard() {
  return (
    <div className={styles.skeletonCard}>
      <div className={`${styles.skeleton} ${styles.skeletonImage}`} />
      <div className={styles.skeletonContent}>
        <div className={styles.skeletonRow}>
          <div className={`${styles.skeleton} ${styles.skeletonBadge}`} />
          <div className={`${styles.skeleton} ${styles.skeletonTime}`} />
        </div>
        <div className={`${styles.skeleton} ${styles.skeletonTitle}`} />
        <div className={`${styles.skeleton} ${styles.skeletonTitleShort}`} />
        <div className={`${styles.skeleton} ${styles.skeletonSummary}`} />
        <div className={`${styles.skeleton} ${styles.skeletonSummaryShort}`} />
        <div className={styles.skeletonFooter}>
          <div className={`${styles.skeleton} ${styles.skeletonMeta}`} />
          <div className={styles.skeletonChips}>
            <div className={`${styles.skeleton} ${styles.skeletonChip}`} />
            <div className={`${styles.skeleton} ${styles.skeletonChip}`} />
          </div>
        </div>
      </div>
    </div>
  );
}

function SidebarSkeleton() {
  return (
    <div className={styles.sidebarSkeleton}>
      <div className={`${styles.skeleton} ${styles.sidebarTitle}`} />
      {[1, 2, 3, 4, 5, 6].map((i) => (
        <div key={i} className={`${styles.skeleton} ${styles.sidebarItem}`} />
      ))}
    </div>
  );
}

export function LoadingScreen() {
  return (
    <div className={styles.wrapper}>
      <div className={styles.main}>
        <div className={styles.heroSkeleton}>
          <div className={`${styles.skeleton} ${styles.heroDate}`} />
          <div className={`${styles.skeleton} ${styles.heroHeading}`} />
          <div className={`${styles.skeleton} ${styles.heroSubtitle}`} />
        </div>
        <div className={`card-grid ${styles.grid}`}>
          <SkeletonCard />
          <SkeletonCard />
          <SkeletonCard />
          <SkeletonCard />
          <SkeletonCard />
          <SkeletonCard />
        </div>
      </div>
      <div className={styles.sidebar}>
        <SidebarSkeleton />
      </div>
    </div>
  );
}

export function FeedLoadingSkeleton() {
  return (
    <div className={`card-grid`}>
      <SkeletonCard />
      <SkeletonCard />
      <SkeletonCard />
      <SkeletonCard />
      <SkeletonCard />
      <SkeletonCard />
    </div>
  );
}
