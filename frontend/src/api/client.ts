import type {
  PaginatedStockResponse,
  SectorNode,
  SectorPatch,
  SectorPayload,
  StockListParams,
  StockPatch,
  StockPayload,
  StockRow
} from '../types/domain';

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const response = await fetch(`/api/v1${path}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...options.headers
    }
  });

  if (!response.ok) {
    let message = `Request failed: ${response.status}`;
    try {
      const body = (await response.json()) as { error?: string };
      if (body.error) {
        message = body.error;
      }
    } catch {
      // Keep the status-based message when the server does not return JSON.
    }
    throw new Error(message);
  }

  if (response.status === 204) {
    return undefined as T;
  }

  return response.json() as Promise<T>;
}

export function listStocks(params: StockListParams): Promise<PaginatedStockResponse> {
  const search = new URLSearchParams({
    page: String(params.page),
    page_size: String(params.page_size)
  });
  if (params.q) {
    search.set('q', params.q);
  }
  if (params.sector_id) {
    search.set('sector_id', String(params.sector_id));
  }
  return request<PaginatedStockResponse | StockRow[]>(`/stocks?${search.toString()}`).then((body) => {
    if (Array.isArray(body)) {
      return {
        items: body,
        total: body.length,
        page: params.page,
        page_size: params.page_size,
        total_pages: body.length === 0 ? 0 : Math.ceil(body.length / params.page_size)
      };
    }
    return {
      items: body.items ?? [],
      total: body.total ?? 0,
      page: body.page ?? params.page,
      page_size: body.page_size ?? params.page_size,
      total_pages: body.total_pages ?? 0
    };
  });
}

export function createStock(payload: StockPayload): Promise<StockRow> {
  return request<StockRow>('/stocks', {
    method: 'POST',
    body: JSON.stringify(payload)
  });
}

export function updateStock(id: number, payload: StockPatch): Promise<StockRow> {
  return request<StockRow>(`/stocks/${id}`, {
    method: 'PATCH',
    body: JSON.stringify(payload)
  });
}

export function deleteStock(id: number): Promise<StockRow> {
  return request<StockRow>(`/stocks/${id}`, { method: 'DELETE' });
}

export function listSectors(flat = false): Promise<SectorNode[]> {
  return request<SectorNode[]>(`/sectors${flat ? '?flat=true' : ''}`);
}

export function createSector(payload: SectorPayload): Promise<SectorNode> {
  return request<SectorNode>('/sectors', {
    method: 'POST',
    body: JSON.stringify(payload)
  });
}

export function updateSector(id: number, payload: SectorPatch): Promise<SectorNode> {
  return request<SectorNode>(`/sectors/${id}`, {
    method: 'PATCH',
    body: JSON.stringify(payload)
  });
}

export function deleteSector(id: number): Promise<void> {
  return request<void>(`/sectors/${id}`, { method: 'DELETE' });
}
