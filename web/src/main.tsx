import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { createBrowserRouter, RouterProvider } from 'react-router-dom';
import { Layout } from './components/Layout';
import { HoldingsPage } from './pages/Holdings';
import { OperationsPage } from './pages/Operations';
import { ReconciliationPage } from './pages/Reconciliation';
import { RegistryPage } from './pages/Registry';
import { RequestPage } from './pages/Request';
import { WalletPage } from './pages/Wallet';
import './styles.css';

const queryClient = new QueryClient({ defaultOptions: { queries: { retry: 1 } } });

const router = createBrowserRouter([
  {
    element: <Layout />,
    children: [
      { path: '/', element: <HoldingsPage /> },
      { path: '/wallets/:address', element: <WalletPage /> },
      { path: '/operations', element: <OperationsPage /> },
      { path: '/operations/:id', element: <RequestPage /> },
      { path: '/registry', element: <RegistryPage /> },
      { path: '/reconciliation', element: <ReconciliationPage /> },
    ],
  },
]);

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  </StrictMode>,
);
