// Sends requests to the API.
export class ApiClient {
  constructor(readonly baseUrl: string) {}

  post(path: string, body: unknown): Promise<Response> {
    return fetch(`${this.baseUrl}${path}`, { method: "POST", body: JSON.stringify(body) });
  }
}
