import { NavLink, Outlet, useLocation } from 'react-router-dom';
import { lagLimit, useOverview, type ReconRun, type SyncStatus, type Token } from '../api';
import { shortAddress } from '../format';

export function Layout() {
  const overview = useOverview();
  const token = overview.data?.token;
  const { pathname } = useLocation();
  // Wallet pages belong to the holdings section.
  const holdingsActive = pathname === '/' || pathname.startsWith('/wallets/');

  return (
    <div className="console">
      <aside className="sidebar">
        <div className="brand">
          <span className="brand-mark" aria-hidden="true">
            <i />
            <i />
            <i />
          </span>
          <span>
            STO Ledger
            <small>운영 콘솔</small>
          </span>
        </div>
        <nav aria-label="콘솔 메뉴">
          <NavLink to="/" className={holdingsActive ? 'nav-link active' : 'nav-link'}>
            보유 현황
          </NavLink>
          <NavLink to="/operations" className="nav-link">
            업무 처리
            {overview.data?.requests && <OpenBadge counts={overview.data.requests} />}
          </NavLink>
          <NavLink to="/registry" className="nav-link">
            투자자 등록부
          </NavLink>
          <NavLink to="/reconciliation" className="nav-link">
            대사
            <ReconBadge run={overview.data?.reconciliation} />
          </NavLink>
        </nav>
        <div className="sidebar-foot">
          {token && (
            <>
              <span>{token.network}</span>
              <span className="mono">체인 {token.chainId}</span>
            </>
          )}
        </div>
      </aside>

      <div className="main">
        <header className="topbar">
          <div>
            {token ? (
              <>
                <h1>{token.name}</h1>
                <p className="token-meta">
                  <span className="pill">{token.symbol}</span>
                  <span>{token.securityCode}</span>
                  {token.explorer ? (
                    <a className="mono" href={`${token.explorer}/address/${token.address}`} target="_blank" rel="noreferrer">
                      토큰 {shortAddress(token.address)} ↗
                    </a>
                  ) : (
                    <span className="mono" title={token.address}>
                      토큰 {shortAddress(token.address)}
                    </span>
                  )}
                </p>
              </>
            ) : (
              <h1>{overview.isError ? '원장 서버에 연결할 수 없습니다' : '불러오는 중'}</h1>
            )}
          </div>
          <SyncBadge sync={overview.data?.sync} token={token} offline={overview.isError} />
        </header>
        <main className="content">
          <Outlet />
        </main>
      </div>
    </div>
  );
}

function SyncBadge({ sync, token, offline }: { sync?: SyncStatus; token?: Token; offline: boolean }) {
  if (offline) return <span className="sync sync-down">원장 서버 응답 없음</span>;
  if (!sync) return null;
  if (sync.headBlock == null) {
    return <span className="sync sync-down">노드 응답 없음 · 블록 #{sync.indexedBlock ?? '–'}까지 반영</span>;
  }
  const behind = sync.lag ?? 0;
  const lagging = behind > lagLimit(token);
  const finalized = token?.finality === 'finalized';
  return (
    <span
      className={`sync ${lagging ? 'sync-behind' : 'sync-ok'}`}
      title={finalized ? '원장은 finalized 블록까지만 반영합니다 (Sepolia는 약 15분 뒤처짐)' : '원장에 반영된 블록 / 체인의 최신 블록'}
    >
      {finalized ? '확정 블록' : '블록'} #{sync.indexedBlock ?? '–'} 반영 · 최신 #{sync.headBlock}
      {(lagging || finalized) && behind > 0 && ` (${behind}블록 뒤)`}
    </span>
  );
}

function ReconBadge({ run }: { run?: ReconRun | null }) {
  if (!run) return null;
  if (run.error) return <span className="nav-badge warn">오류</span>;
  if (run.mismatches > 0) return <span className="nav-badge bad">{run.mismatches}</span>;
  return <span className="nav-badge ok" aria-label="일치" />;
}

function OpenBadge({ counts }: { counts: Record<string, number> }) {
  const open = (counts.requested ?? 0) + (counts.signed ?? 0) + (counts.sent ?? 0);
  return open > 0 ? <span className="nav-badge warn">{open}</span> : null;
}
