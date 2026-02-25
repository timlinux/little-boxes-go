const API_BASE = '/api/v1';

class GameAPI {
  constructor() {
    this.sessionId = null;
  }

  async request(method, path, body = null) {
    const options = {
      method,
      headers: {
        'Content-Type': 'application/json',
      },
    };

    if (body) {
      options.body = JSON.stringify(body);
    }

    const response = await fetch(`${API_BASE}${path}`, options);

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.message || 'API request failed');
    }

    return response.json();
  }

  async createSession(config = null) {
    const result = await this.request('POST', '/sessions', config ? { config } : {});
    this.sessionId = result.session_id;
    return this.sessionId;
  }

  async deleteSession() {
    if (this.sessionId) {
      await this.request('DELETE', `/sessions/${this.sessionId}`);
      this.sessionId = null;
    }
  }

  async startGame(config = null) {
    return this.request('POST', `/sessions/${this.sessionId}/start`, config ? { config } : {});
  }

  async startRound() {
    return this.request('POST', `/sessions/${this.sessionId}/round`);
  }

  async resetGame() {
    return this.request('POST', `/sessions/${this.sessionId}/reset`);
  }

  async movePlayer(playerId, direction) {
    return this.request('POST', `/sessions/${this.sessionId}/move`, {
      player_id: playerId,
      direction,
    });
  }

  async setPlayerPosition(playerId, position) {
    return this.request('POST', `/sessions/${this.sessionId}/position`, {
      player_id: playerId,
      position,
    });
  }

  async getState() {
    return this.request('GET', `/sessions/${this.sessionId}/state`);
  }

  async getConfig() {
    return this.request('GET', `/sessions/${this.sessionId}/config`);
  }

  async getStats() {
    return this.request('GET', `/sessions/${this.sessionId}/stats`);
  }

  async update(dt) {
    return this.request('POST', `/sessions/${this.sessionId}/update`, { dt });
  }

  async saveStats() {
    return this.request('POST', `/sessions/${this.sessionId}/stats/save`);
  }

  async healthCheck() {
    return this.request('GET', '/health');
  }
}

export const api = new GameAPI();
export default api;
