export interface HealthResponse {
  status: string;
  service: string;
  started_at: string;
}

export async function fetchHealth(): Promise<HealthResponse> {
  const response = await fetch('/healthz');
  if (!response.ok) {
    throw new Error(`Health request failed: ${response.status}`);
  }
  return response.json() as Promise<HealthResponse>;
}
