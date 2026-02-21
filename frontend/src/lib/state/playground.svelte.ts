export interface Header {
	key: string;
	value: string;
}

export interface HistoryItem {
	id: string;
	method: string;
	url: string;
	headers: Header[];
	body: string;
	timestamp: number;
}

export interface ProxyResponse {
	ok: boolean;
	error?: string;
	status: number;
	statusText: string;
	durationMs: number;
	responseHeaders: Record<string, string[]>;
	contentType: string;
	bodyText?: string;
	bodyBase64?: string;
	isBinary: boolean;
	isJson: boolean;
}

const MAX_HISTORY = 20;

function loadHistory(): HistoryItem[] {
	if (typeof window === 'undefined') return [];
	try {
		const stored = localStorage.getItem('http-playground-history');
		return stored ? JSON.parse(stored) : [];
	} catch {
		return [];
	}
}

function saveHistory(items: HistoryItem[]) {
	if (typeof window === 'undefined') return;
	localStorage.setItem('http-playground-history', JSON.stringify(items));
}

class PlaygroundState {
	method = $state<string>('GET');
	url = $state<string>('');
	headers = $state<Header[]>([{ key: 'Content-Type', value: 'application/json' }]);
	body = $state<string>('');
	loading = $state<boolean>(false);
	response = $state<ProxyResponse | null>(null);
	history = $state<HistoryItem[]>([]);

	constructor() {
		if (typeof window !== 'undefined') {
			this.history = loadHistory();
		}
	}

	addHeader() {
		this.headers.push({ key: '', value: '' });
	}

	removeHeader(index: number) {
		this.headers.splice(index, 1);
	}

	updateHeader(index: number, field: 'key' | 'value', value: string) {
		if (index >= 0 && index < this.headers.length) {
			this.headers[index][field] = value;
		}
	}

	addToHistory() {
		if (!this.url.trim()) return;

		const item: HistoryItem = {
			id: crypto.randomUUID(),
			method: this.method,
			url: this.url,
			headers: [...this.headers],
			body: this.body,
			timestamp: Date.now()
		};

		const newHistory = [item, ...this.history].slice(0, MAX_HISTORY);
		this.history = newHistory;
		saveHistory(newHistory);
	}

	loadFromHistory(item: HistoryItem) {
		this.method = item.method;
		this.url = item.url;
		this.headers = [...item.headers];
		this.body = item.body;
	}

	clearHistory() {
		this.history = [];
		if (typeof window !== 'undefined') {
			localStorage.removeItem('http-playground-history');
		}
	}

	removeHistoryItem(id: string) {
		const newHistory = this.history.filter(item => item.id !== id);
		this.history = newHistory;
		saveHistory(newHistory);
	}

	async sendRequest() {
		if (!this.url.trim()) {
			this.response = {
				ok: false,
				error: 'URL is required',
				status: 0,
				statusText: '',
				durationMs: 0,
				responseHeaders: {},
				contentType: '',
				isBinary: false,
				isJson: false
			};
			return;
		}

		this.loading = true;
		this.response = null;

		const headerMap: Record<string, string> = {};
		this.headers.forEach(h => {
			if (h.key.trim()) {
				headerMap[h.key.trim()] = h.value;
			}
		});

		try {
			const res = await fetch('/api/request', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					method: this.method,
					url: this.url,
					headers: headerMap,
					body: this.body
				})
			});

			const data: ProxyResponse = await res.json();
			this.response = data;

			if (data.ok || data.status > 0) {
				this.addToHistory();
			}
		} catch (err) {
			this.response = {
				ok: false,
				error: err instanceof Error ? err.message : 'Request failed',
				status: 0,
				statusText: '',
				durationMs: 0,
				responseHeaders: {},
				contentType: '',
				isBinary: false,
				isJson: false
			};
		} finally {
			this.loading = false;
		}
	}
}

export const playground = new PlaygroundState();
