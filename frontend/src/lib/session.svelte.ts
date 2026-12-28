import { api } from './api.ts';
import type { User, WorkspaceSettings } from './types.ts';

const USER_KEY = 'takarin_user';
const TOKEN_KEY = 'takarin_token';
const LAST_PROJECT_KEY = 'takarin_last_project';
const DEFAULT_PROJECT = 'demo-video-editor';

const DEMO_USER: User = {
	id: 1,
	full_name: 'Raka Pratama',
	studio_name: 'Studio Takar Demo',
	email: 'demo@takarin.app',
	is_demo: true
};

/** Storage bisa tidak ada (SSR) atau diblokir browser, jadi semua akses lewat sini. */
function storage(kind: 'local' | 'session'): Storage | null {
	try {
		if (typeof window === 'undefined') return null;
		return kind === 'local' ? window.localStorage : window.sessionStorage;
	} catch {
		return null;
	}
}

function read(key: string): string | null {
	return storage('local')?.getItem(key) ?? storage('session')?.getItem(key) ?? null;
}

function write(kind: 'local' | 'session', key: string, value: string) {
	try {
		storage(kind)?.setItem(key, value);
	} catch {
		// kuota penuh / mode privat: sesi tetap jalan di memori
	}
}

function remove(key: string) {
	storage('local')?.removeItem(key);
	storage('session')?.removeItem(key);
}

class AppSession {
	user = $state<User>({ ...DEMO_USER });
	token = $state('');
	settings = $state<WorkspaceSettings>({
		full_name: DEMO_USER.full_name,
		studio_name: DEMO_USER.studio_name,
		email: DEMO_USER.email,
		whatsapp_business: '6281200000001',
		timezone: 'WIB (Asia/Jakarta)',
		default_payment_terms: 'DP 50% setelah Change Order disetujui, pelunasan maksimal H+3.',
		avatar_url: '',
		studio_logo_url: '',
		google_calendar_connected: false
	});
	unreadCount = $state(2);
	loaded = $state(false);
	/** Slug proyek terakhir yang dibuka; tujuan menu "Proyek Aktif". */
	lastProject = $state(DEFAULT_PROJECT);

	/** Pulihkan sesi dari storage. Dipanggil sekali dari +layout saat aplikasi dimuat. */
	restore() {
		this.lastProject = read(LAST_PROJECT_KEY) || DEFAULT_PROJECT;
		const raw = read(USER_KEY);
		if (!raw) return;
		try {
			const saved = JSON.parse(raw) as Partial<User> | null;
			if (!saved || typeof saved.id !== 'number' || typeof saved.full_name !== 'string') {
				throw new Error('sesi tidak valid');
			}
			this.user = { ...DEMO_USER, is_demo: false, ...saved };
			this.token = read(TOKEN_KEY) ?? '';
		} catch {
			remove(USER_KEY);
			remove(TOKEN_KEY);
		}
	}

	async refreshMeta() {
		try {
			const [st, notif] = await Promise.all([
				api<WorkspaceSettings>('/api/settings'),
				api<{ unread_count: number }>('/api/notifications')
			]);
			this.settings = st;
			this.unreadCount = notif.unread_count;
			// /api/settings berisi identitas workspace demo, jadi jangan menimpa nama akun yang login.
			if (this.user.is_demo) {
				this.user = {
					...this.user,
					full_name: st.full_name || this.user.full_name,
					studio_name: st.studio_name || this.user.studio_name,
					email: st.email || this.user.email
				};
			}
			this.loaded = true;
		} catch {
			// keep graceful defaults
		}
	}

	/** remember = true: tetap masuk setelah browser ditutup. false: hanya selama tab terbuka. */
	login(user: User, token: string, remember: boolean) {
		remove(USER_KEY);
		remove(TOKEN_KEY);
		this.user = user;
		this.token = token;
		const kind = remember ? 'local' : 'session';
		write(kind, USER_KEY, JSON.stringify(user));
		write(kind, TOKEN_KEY, token);
	}

	/** Perbarui profil tanpa mengubah pilihan "Ingat saya". */
	updateUser(patch: Partial<User>) {
		this.user = { ...this.user, ...patch };
		for (const kind of ['local', 'session'] as const) {
			if (storage(kind)?.getItem(USER_KEY)) write(kind, USER_KEY, JSON.stringify(this.user));
		}
	}

	openedProject(slug: string) {
		this.lastProject = slug;
		write('local', LAST_PROJECT_KEY, slug);
	}

	/** Proyek sudah tidak ada: jangan biarkan menu mengarah ke halaman 404. */
	forgetProject(slug: string) {
		if (this.lastProject !== slug) return;
		this.lastProject = DEFAULT_PROJECT;
		remove(LAST_PROJECT_KEY);
	}

	logout() {
		remove(USER_KEY);
		remove(TOKEN_KEY);
		remove(LAST_PROJECT_KEY);
		this.user = { ...DEMO_USER };
		this.token = '';
		this.lastProject = DEFAULT_PROJECT;
	}
}

export const session = new AppSession();
