import { KeywordManager } from '../components/KeywordManager';
import { CategoryManager } from '../components/CategoryManager';
import { KeywordNewsList } from '../components/KeywordNewsList';
import { useKeywords } from '../hooks/useKeywords';
import styles from './MyKeywordsPage.module.css';

export function MyKeywordsPage() {
  const { keywords } = useKeywords();

  return (
    <div className={styles.wrapper}>
      <header className={styles.header}>
        <h1 className={styles.title}>설정</h1>
        <p className={styles.description}>
          관심 키워드와 카테고리를 설정하고 맞춤 뉴스를 받아보세요
        </p>
      </header>

      <section className={styles.section}>
        <h2 className={styles.sectionTitle}>관심 카테고리</h2>
        <p className={styles.sectionDescription}>
          추가한 카테고리는 메인 페이지에서 탭으로 표시됩니다
        </p>
        <CategoryManager />
      </section>

      <section className={styles.section}>
        <h2 className={styles.sectionTitle}>관심 키워드</h2>
        <p className={styles.sectionDescription}>
          키워드를 추가하면 관련 뉴스를 아래에서 모아볼 수 있습니다
        </p>
        <KeywordManager />
      </section>

      <section className={styles.section}>
        <h2 className={styles.sectionTitle}>키워드 관련 뉴스</h2>
        <KeywordNewsList keywords={keywords} />
      </section>
    </div>
  );
}
