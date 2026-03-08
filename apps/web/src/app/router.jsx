import { lazy, Suspense } from 'react';
import { createBrowserRouter } from 'react-router-dom';
import { Layout } from '@/shared/components/Layout';
import { LoadingScreen } from '@/shared/components/LoadingScreen';
import { SuspenseFallback } from '@/shared/components/SuspenseFallback';

const HomePage = lazy(() =>
  import('@/features/news/pages/HomePage.jsx').then((m) => ({ default: m.HomePage }))
);
const ArticlePage = lazy(() =>
  import('@/features/news/pages/ArticlePage.jsx').then((m) => ({ default: m.ArticlePage }))
);
const MyKeywordsPage = lazy(() =>
  import('@/features/keywords/pages/MyKeywordsPage.jsx').then((m) => ({ default: m.MyKeywordsPage }))
);

const router = createBrowserRouter([
  {
    path: '/',
    element: <Layout />,
    children: [
      {
        index: true,
        element: (
          <Suspense fallback={<LoadingScreen />}>
            <HomePage />
          </Suspense>
        ),
      },
      {
        path: 'article/:id',
        element: (
          <Suspense fallback={<SuspenseFallback />}>
            <ArticlePage />
          </Suspense>
        ),
      },
      {
        path: 'my-keywords',
        element: (
          <Suspense fallback={<SuspenseFallback />}>
            <MyKeywordsPage />
          </Suspense>
        ),
      },
    ],
  },
]);

export { router };
