export type SyncDirection = "pull" | "push";
export type SyncHistoryResult = "success" | "not_modified" | "conflict" | "not_found" | "error";

export interface SyncHistoryEntry {
  id: number;
  created_at: string;
  direction: SyncDirection;
  api_key_name: string;
  result: SyncHistoryResult;
  status_code: number;
  size_bytes: number;
  duration_ms: number;
  client_ip?: string;
  user_agent?: string;
  device_name?: string;
  error?: string;
  etag_result?: string;
}

export interface SyncHistoryListResponse {
  items: SyncHistoryEntry[];
  total: number;
}

export interface SyncHistoryKeyStats {
  api_key_name: string;
  pulls: number;
  pushes: number;
  success: number;
  not_modified: number;
  failures: number;
  conflicts: number;
  bytes_pulled: number;
  bytes_pushed: number;
  last_activity?: string;
}

export interface SyncHistoryStats {
  total_pulls: number;
  total_pushes: number;
  success: number;
  not_modified: number;
  failures: number;
  conflicts: number;
  bytes_pulled: number;
  bytes_pushed: number;
  last_activity?: string;
  by_key: SyncHistoryKeyStats[];
}

export interface SyncHistoryQuery {
  from?: string; // ISO
  to?: string;
  direction?: SyncDirection | "";
  api_key_name?: string;
  result?: SyncHistoryResult | "";
  limit?: number;
  offset?: number;
}
