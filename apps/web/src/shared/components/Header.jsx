import { NavLink } from 'react-router-dom';
import { Button, useTheme } from 'trust-ui-react';
import styles from './Header.module.css';

const NAV_ITEMS = [
  { path: '/', label: '오늘의 뉴스' },
  { path: '/my-keywords', label: '설정' },
];

export function Header() {
  const { theme, toggleTheme } = useTheme();

  return (
    <header className={styles.header}>
      <div className={styles.inner}>
        <NavLink to="/" className={styles.logo}>
          NeutralNews
        </NavLink>

        <nav className={styles.nav}>
          {NAV_ITEMS.map(({ path, label }) => (
            <NavLink
              key={path}
              to={path}
              end={path === '/'}
              className={({ isActive }) =>
                `${styles.navLink} ${isActive ? styles.navLinkActive : ''}`
              }
            >
              {label}
            </NavLink>
          ))}
        </nav>

        <Button
          variant="ghost"
          size="md"
          onClick={toggleTheme}
          aria-label={theme === 'dark' ? '라이트 모드로 전환' : '다크 모드로 전환'}
          className={styles.themeButton}
        >
          {theme === 'dark' ? '☀️' : '🌙'}
        </Button>
      </div>
    </header>
  );
}
