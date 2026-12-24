import { api } from './api.ts';
import type { User, WorkspaceSettings } from './types.ts';

class AppSession {
	user = $state<User>({
		id: 1,
		full_name: 'Raka Pratama',
		studio_name: 'Studio Takar Demo',
		email: 'demo@takarin.app',
		is_demo: true
	});
	settings = $state<WorkspaceSettings>({
		full_name: 'Raka Pratama',
		studio_name: 'Studio Takar Demo',
		email: 'demo@takarin.app',
		whatsapp_business: '6281200000001',
		timezone: 'WIB (Asia/Jakarta)',
		default_payment_terms: 'DP 50% setelah Change Order disetujui, pelunasan maksimal H+3.',
		avatar_url: '',
		studio_logo_url: '',
		google_calendar_connected: false
	});
	unreadCount = $state(2);
	loaded = $state(false);

	async refreshMeta() {
		try {
			const [st, notif] = await Promise.all([
				api<WorkspaceSettings>('/api/settings'),
				api<{ unread_count: number }>('/api/notifications')
			]);
			this.settings = st;
			this.unreadCount = notif.unread_count;
			this.user = {
				...this.user,
				full_name: st.full_name || this.user.full_name,
				studio_name: st.studio_name || this.user.studio_name,
				email: st.email || this.user.email
			};
			this.loaded = true;
		} catch {
			// keep graceful defaults
		}
	}

	setUser(u: User) {
		this.user = u;
		if (typeof localStorage !== 'undefined') {
			localStorage.setItem('takarin_user', JSON.stringify(u));
		}
	}

	logout() {
		if (typeof localStorage !== 'undefined') {
			localStorage.removeItem('takarin_user');
		}
	}
}

export const session = new AppSession();
