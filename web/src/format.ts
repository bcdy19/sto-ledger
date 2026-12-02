import type { Amount, LedgerEvent } from './api';

const units = new Intl.NumberFormat('ko-KR');

export function amount(value: Amount | null | undefined): string {
  if (value == null) return '–';
  return units.format(BigInt(value));
}

export function ratio(part: Amount, whole: Amount): number {
  const w = BigInt(whole);
  if (w === 0n) return 0;
  return Number((BigInt(part) * 10000n) / w) / 100;
}

export function shortAddress(address: string): string {
  return `${address.slice(0, 6)}…${address.slice(-4)}`;
}

export function shortHash(hash: string): string {
  return `${hash.slice(0, 10)}…`;
}

export function sameAddress(a: string | null | undefined, b: string | null | undefined): boolean {
  return !!a && !!b && a.toLowerCase() === b.toLowerCase();
}

const relative = new Intl.RelativeTimeFormat('ko', { numeric: 'auto' });

export function ago(iso: string, now = Date.now()): string {
  const seconds = Math.round((new Date(iso).getTime() - now) / 1000);
  if (Math.abs(seconds) < 60) return relative.format(seconds, 'second');
  const minutes = Math.round(seconds / 60);
  if (Math.abs(minutes) < 60) return relative.format(minutes, 'minute');
  const hours = Math.round(minutes / 60);
  if (Math.abs(hours) < 24) return relative.format(hours, 'hour');
  return relative.format(Math.round(hours / 24), 'day');
}

export function dateTime(iso: string): string {
  return new Date(iso).toLocaleString('ko-KR', { dateStyle: 'short', timeStyle: 'medium' });
}

const eventNames: Record<string, string> = {
  Issued: '발행',
  Redeemed: '말소',
  BookTransfer: '계좌대체',
  Transfer: '지갑 이전',
  Pledged: '질권 설정',
  PledgeReleased: '질권 해제',
  Seized: '압류',
  SeizureReleased: '압류 해제',
  Restricted: '처분제한',
  RestrictionReleased: '처분제한 해제',
  AgentSet: '에이전트 지정',
  InvestorRegistered: '투자자 등록',
  InvestorVerificationChanged: '검증 상태 변경',
};

export function eventName(event: LedgerEvent): string {
  if (event.event === 'InvestorVerificationChanged') return event.detail.verified ? '거래 복구' : '거래 정지';
  return eventNames[event.event] ?? event.event;
}

// Groups events for the colour of their badge.
export function eventTone(event: string): 'credit' | 'debit' | 'lock' | 'unlock' | 'neutral' {
  switch (event) {
    case 'Issued':
      return 'credit';
    case 'Redeemed':
      return 'debit';
    case 'Pledged':
    case 'Seized':
    case 'Restricted':
      return 'lock';
    case 'PledgeReleased':
    case 'SeizureReleased':
    case 'RestrictionReleased':
      return 'unlock';
    default:
      return 'neutral';
  }
}

export const scopeNames: Record<string, string> = {
  supply: '총발행',
  institution: '기관',
  wallet: '지갑',
  pledge: '질권',
  restriction: '처분제한',
  investor: '투자자',
  agent: '에이전트',
};

const fieldNames: Record<string, string> = {
  totalSupply: '총발행량',
  balance: '잔고',
  available: '처분가능',
  pledged: '질권 합계',
  seized: '압류',
  restricted: '처분제한 합계',
  institution: '소속 기관',
  verified: '거래 가능',
};

export function fieldName(field: string, pledgeeLabel?: string): string {
  if (field.startsWith('pledgee ')) return `질권자 ${pledgeeLabel ?? shortAddress(field.slice(8))}`;
  if (field.startsWith('reason ')) return `사유 ${field.slice(7)}`;
  return fieldNames[field] ?? field;
}

export const triggerNames: Record<string, string> = { schedule: '자동', console: '콘솔', cli: 'CLI' };

// Ledger minus chain for numeric values, e.g. "+7" or "−200".
export function difference(ledger: string, chain: string): string | null {
  if (!/^-?\d+$/.test(ledger) || !/^-?\d+$/.test(chain)) return null;
  const d = BigInt(ledger) - BigInt(chain);
  if (d === 0n) return '0';
  return d > 0n ? `+${units.format(d)}` : `−${units.format(-d)}`;
}

export const kindNames: Record<string, string> = {
  issue: '발행',
  redeem: '말소',
  bookTransfer: '계좌대체',
  pledge: '질권 설정',
  releasePledge: '질권 해제',
  seize: '압류',
  releaseSeizure: '압류 해제',
  restrict: '처분제한',
  releaseRestriction: '처분제한 해제',
  registerInvestor: '투자자 등록',
  setVerified: '거래 정지·복구',
};

export const statusNames: Record<string, string> = {
  requested: '요청',
  signed: '서명',
  sent: '전송',
  executed: '확정',
  failed: '실행 실패',
  rejected: '사전 거절',
};

export function kindName(kind: string, verified?: boolean): string {
  if (kind === 'setVerified' && verified != null) return verified ? '거래 복구' : '거래 정지';
  return kindNames[kind] ?? kind;
}
