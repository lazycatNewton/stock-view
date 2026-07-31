export type Market = 'SH' | 'SZ' | 'BJ';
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
  sectors: SectorNode[];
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
}

export interface StockPayload {
  code: string;
  name: string;
  market: Market;
  sector_ids?: number[];
}

export interface StockPatch {
  code?: string;
  name?: string;
  market?: Market;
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
