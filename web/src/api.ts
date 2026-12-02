import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

// Amounts arrive as decimal strings (uint256 does not fit a JS number).
export type Amount = string;

export type Token = {
  chainId: number;
  network: string;
  address: string;
  registry: string;
  name: string;
  symbol: string;
  securityCode: string;
  // "latest" on the local QBFT chain; "finalized" on public chains, where the book trails the head.
  finality: 'latest' | 'finalized';
  explorer?: string;
};

export type SyncStatus = {
  indexedBlock: number | null;
  indexedAt: string | null;
  headBlock: number | null;
  lag: number | null;
};

export type InstitutionTotal = { institution: string; balance: Amount; wallets: number };

export type ReconRun = {
  id: number;
  block: number;
  trigger: 'schedule' | 'console' | 'cli' | string;
  startedAt: string;
  finishedAt: string;
  checks: number;
  mismatches: number;
  error: string | null;
};

export type ReconItem = {
  scope: string;
  subject: string;
  subjectLabel?: string;
  field: string;
  pledgeeLabel?: string;
  ledgerValue: string;
  chainValue: string;
};

export type ReconRunDetail = ReconRun & { items: ReconItem[] };

export type LedgerAction = { id: number; action: string; reason: string; runId: number | null; createdAt: string };

export type Overview = {
  token: Token;
  sync: SyncStatus;
  reconciliation: ReconRun | null;
  requests: Record<string, number> | null;
  summary: {
    totalSupply: Amount;
    investors: number;
    holders: number;
    instructions: number;
    events: number;
    institutions: InstitutionTotal[];
  };
};

export type Holding = {
  wallet: string;
  label?: string;
  institution: string;
  verified: boolean;
  balance: Amount;
  available: Amount;
  pledged: Amount;
  seized: Amount;
  restricted: Amount;
  updatedBlock: number;
};

export type LedgerEvent = {
  blockNumber: number;
  blockTime: string;
  txHash: string;
  logIndex: number;
  event: string;
  instructionId: string | null;
  instructionLabel?: string;
  wallet: string | null;
  walletLabel?: string;
  counterparty: string | null;
  counterpartyLabel?: string;
  amount: Amount | null;
  detail: { after?: Amount; reason?: number; institution?: string; verified?: boolean };
};

export type WalletDetail = {
  holding: Holding;
  pledges: { pledgee: string; pledgeeLabel?: string; amount: Amount }[];
  restrictions: { reason: number; amount: Amount }[];
  events: LedgerEvent[];
};

export class ApiError extends Error {
  constructor(readonly status: number, message: string) {
    super(message);
  }
}

async function get<T>(path: string): Promise<T> {
  return send<T>(path);
}

async function send<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(path, init);
  if (!response.ok) {
    const body = await response.json().catch(() => ({}));
    throw new ApiError(response.status, body.error ?? response.statusText);
  }
  return response.json() as Promise<T>;
}

// The ledger follows a 2-second block chain, so the console polls instead of asking for a refresh.
const live = { refetchInterval: 3000 };

// How far behind the head the book may be before the console calls it lagging.
export const lagLimit = (token?: Token) => (token?.finality === 'finalized' ? 160 : 2);

export const useOverview = () => useQuery({ queryKey: ['overview'], queryFn: () => get<Overview>('/api/overview'), ...live });
export const useHoldings = () => useQuery({ queryKey: ['holdings'], queryFn: () => get<Holding[]>('/api/holdings'), ...live });
export const useEvents = (limit = 12) =>
  useQuery({ queryKey: ['events', limit], queryFn: () => get<LedgerEvent[]>(`/api/events?limit=${limit}`), ...live });
export const useWallet = (address: string) =>
  useQuery({ queryKey: ['wallet', address], queryFn: () => get<WalletDetail>(`/api/wallets/${address}`), ...live });

export const useRuns = () => useQuery({ queryKey: ['runs'], queryFn: () => get<ReconRun[]>('/api/reconciliations'), ...live });
export const useRun = (id: number | 'latest') =>
  useQuery({ queryKey: ['run', id], queryFn: () => get<ReconRunDetail>(`/api/reconciliations/${id}`), ...live, retry: false });
export const useActions = () => useQuery({ queryKey: ['actions'], queryFn: () => get<LedgerAction[]>('/api/ledger/actions'), ...live });

const json = (body: unknown): RequestInit => ({
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify(body),
});

export function useStartRun() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: () => send<ReconRunDetail>('/api/reconciliations', { method: 'POST' }),
    onSuccess: () => client.invalidateQueries(),
  });
}

export function useRebuild() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: { reason: string; runId?: number }) => send<{ actionId: number }>('/api/ledger/rebuild', json(body)),
    onSuccess: () => client.invalidateQueries(),
  });
}

export type RequestKind =
  | 'issue'
  | 'redeem'
  | 'bookTransfer'
  | 'pledge'
  | 'releasePledge'
  | 'seize'
  | 'releaseSeizure'
  | 'restrict'
  | 'releaseRestriction'
  | 'registerInvestor'
  | 'setVerified';

export type RequestInput = {
  kind: RequestKind;
  wallet: string;
  counterparty?: string;
  amount?: string;
  reason?: number;
  institution?: string;
  investorRef?: string;
  verified?: boolean;
  callbackUrl?: string;
};

export type RequestStatus = 'requested' | 'signed' | 'sent' | 'executed' | 'failed' | 'rejected';

export type OpsRequest = {
  id: number;
  kind: RequestKind;
  params: RequestInput;
  instruction: string | null;
  status: RequestStatus;
  signer: string | null;
  signerLabel?: string;
  nonce: number | null;
  txHash: string | null;
  blockNumber: number | null;
  gasUsed: number | null;
  error: string | null;
  errorText?: string;
  walletLabel?: string;
  counterpartyLabel?: string;
  createdAt: string;
  signedAt: string | null;
  sentAt: string | null;
  finishedAt: string | null;
  timeline?: { status: RequestStatus; note: string | null; at: string }[];
  callbacks?: { id: number; url: string; status: string; attempts: number; lastError: string | null; deliveredAt: string | null }[];
};

export type RequestList = { requests: OpsRequest[]; counts: Partial<Record<RequestStatus, number>> };

export type Registry = {
  investors: {
    wallet: string;
    label?: string;
    investorId: string;
    institution: string;
    verified: boolean;
    registeredBlock: number;
    balance: Amount;
  }[];
  agents: { agent: string; label?: string; institution: string }[];
  known: { address: string; label: string }[];
};

// Polls faster while requests move through their steps.
const fast = { refetchInterval: 1500 };

export const useRequests = (status: string) =>
  useQuery({ queryKey: ['requests', status], queryFn: () => get<RequestList>(`/api/requests?limit=50&status=${status}`), ...fast });
export const useRequest = (id: number) => useQuery({ queryKey: ['request', id], queryFn: () => get<OpsRequest>(`/api/requests/${id}`), ...fast });
export const useRegistry = () => useQuery({ queryKey: ['registry'], queryFn: () => get<Registry>('/api/registry'), ...live });

export class RequestError extends ApiError {}

// Sends a request with an idempotency key. The caller keeps the key until the request is accepted,
// so pressing the button again after a timeout cannot create a second request.
export function useCreateRequest() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async ({ key, input }: { key: string; input: RequestInput }) => {
      const response = await fetch('/api/requests', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'Idempotency-Key': key },
        body: JSON.stringify(input),
      });
      const body = await response.json().catch(() => ({}));
      if (!response.ok) throw new RequestError(response.status, body.error ?? response.statusText);
      return { request: body as OpsRequest, replayed: response.headers.get('Idempotent-Replayed') === 'true' };
    },
    onSuccess: () => client.invalidateQueries(),
  });
}
