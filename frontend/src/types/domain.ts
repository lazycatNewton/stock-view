export type Market = 'SH' | 'SZ' | 'BJ';

export type StockStatus = 'active' | 'inactive';

export interface SectorNode {
  id: number;
  name: string;
  parent_id: number | null;
  level: 1 | 2;
  sort_order: number;
  created_at: string;
  updated_at: string;
  children?: SectorNode[];
}

export interface StockRow {
  id: number;
  code: string;
  name: string;
  market: Market;
  status: StockStatus;
  hidden: boolean;
  sectors: SectorNode[];
  created_at: string;
  updated_at: string;
}

export interface PaginatedStockResponse {
  items: StockRow[];
  total: number;
  page: number;
  page_size: number;
  total_pages: number;
}

export interface StockListParams {
  page: number;
  page_size: 20 | 50 | 100;
  q?: string;
  sector_id?: number;
}

export interface StockPayload {
  code: string;
  name: string;
  market: Market;
  status?: StockStatus;
  hidden: boolean;
  sector_ids: number[];
}

export interface StockPatch {
  code?: string;
  name?: string;
  market?: Market;
  status?: StockStatus;
  hidden?: boolean;
  sector_ids?: number[];
}

export interface SectorPayload {
  name: string;
  parent_id: number | null;
  sort_order?: number;
}

export interface SectorPatch {
  name?: string;
  parent_id?: number | null;
  sort_order?: number;
}
