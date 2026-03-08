import { Outlet, ScrollRestoration } from 'react-router-dom';
import { ThemeProvider, ToastProvider } from 'trust-ui-react';
import { Header } from './Header';
import styles from './Layout.module.css';

export function Layout() {
  return (
    <ThemeProvider defaultTheme="light">
      <ToastProvider position="top-right">
        <ScrollRestoration />
        <div className={styles.layout}>
          <Header />
          <main className={styles.main}>
            <div className={styles.container}>
              <Outlet />
            </div>
          </main>
          <footer className={styles.footer}>
            <div className={styles.footerInner}>
              <p className={styles.footerText}>
                © {new Date().getFullYear()} NeutralNews. 균형 잡힌 뉴스.
              </p>
            </div>
          </footer>
        </div>
      </ToastProvider>
    </ThemeProvider>
  );
}
