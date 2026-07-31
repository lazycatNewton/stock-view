export type Market = 'SH' | 'SZ' | 'BJ';

export type StockStatus = 'active' | 'inactive';
export type SectorType = 'industry' | 'notion';

export interface SectorNode {
  id: number;
  name: string;
  type: SectorType;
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
  type: SectorType;
}

export interface SectorPatch {
  name?: string;
  type?: SectorType;
}
