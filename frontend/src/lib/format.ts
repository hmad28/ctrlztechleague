const MONTHS_SHORT = [
	'',
	'Jan',
	'Feb',
	'Mar',
	'Apr',
	'Mei',
	'Jun',
	'Jul',
	'Agu',
	'Sep',
	'Okt',
	'Nov',
	'Des'
];

const MONTHS_LONG = [
	'',
	'Januari',
	'Februari',
	'Maret',
	'April',
	'Mei',
	'Juni',
	'Juli',
	'Agustus',
	'September',
	'Oktober',
	'November',
	'Desember'
];

export function formatRupiah(value: number | null | undefined): string {
	const n = Math.round(value ?? 0);
	const sign = n < 0 ? '-' : '';
	return `${sign}Rp${Math.abs(n).toLocaleString('id-ID')}`;
}

export function formatRupiahSpaced(value: number | null | undefined): string {
	const n = Math.round(value ?? 0);
	return `Rp ${Math.abs(n).toLocaleString('id-ID')}`;
}

export function formatRupiahCompact(value: number | null | undefined): string {
	const n = Math.round(value ?? 0);
	if (n >= 1_000_000) {
		const m = n / 1_000_000;
		return `Rp${Number.isInteger(m) ? m : m.toFixed(1).replace('.', ',')}jt`;
	}
	if (n >= 1_000) {
		return `Rp${Math.round(n / 1_000)}rb`;
	}
	return `Rp${n}`;
}

export function formatDateShort(dateStr: string | null | undefined): string {
	if (!dateStr) return '-';
	const m = dateStr.match(/^(\d{4})-(\d{2})-(\d{2})/);
	if (m) {
		return `${parseInt(m[3], 10)} ${MONTHS_SHORT[parseInt(m[2], 10)]} ${m[1]}`;
	}
	const d = new Date(dateStr);
	if (Number.isNaN(d.getTime())) return dateStr;
	return `${d.getDate()} ${MONTHS_SHORT[d.getMonth() + 1]} ${d.getFullYear()}`;
}

export function formatDateDayMonth(dateStr: string | null | undefined): string {
	if (!dateStr) return '-';
	const m = dateStr.match(/^(\d{4})-(\d{2})-(\d{2})/);
	if (m) {
		return `${parseInt(m[3], 10)} ${MONTHS_SHORT[parseInt(m[2], 10)]}`;
	}
	const d = new Date(dateStr);
	if (Number.isNaN(d.getTime())) return dateStr;
	return `${d.getDate()} ${MONTHS_SHORT[d.getMonth() + 1]}`;
}

export function formatDateLong(dateStr: string | null | undefined): string {
	if (!dateStr) return '-';
	const m = dateStr.match(/^(\d{4})-(\d{2})-(\d{2})/);
	if (m) {
		return `${parseInt(m[3], 10)} ${MONTHS_LONG[parseInt(m[2], 10)]} ${m[1]}`;
	}
	const d = new Date(dateStr);
	if (Number.isNaN(d.getTime())) return dateStr;
	return `${d.getDate()} ${MONTHS_LONG[d.getMonth() + 1]} ${d.getFullYear()}`;
}

export function formatDateTimeWIB(iso: string | null | undefined): string {
	if (!iso) return '-';
	const d = new Date(iso);
	if (Number.isNaN(d.getTime())) return iso;
	const day = d.getDate();
	const mon = MONTHS_SHORT[d.getMonth() + 1];
	const year = d.getFullYear();
	const hh = String(d.getHours()).padStart(2, '0');
	const mm = String(d.getMinutes()).padStart(2, '0');
	return `${day} ${mon} ${year}, ${hh}:${mm} WIB`;
}

export function formatTimeAgo(iso: string): string {
	const d = new Date(iso);
	if (Number.isNaN(d.getTime())) return '';
	const diffMin = Math.floor((Date.now() - d.getTime()) / 60000);
	if (diffMin < 1) return 'Baru saja';
	if (diffMin < 60) return `${diffMin}m lalu`;
	const diffH = Math.floor(diffMin / 60);
	if (diffH < 24) return `${diffH}j lalu`;
	const diffD = Math.floor(diffH / 24);
	if (diffD === 1) return 'Kemarin';
	return `${diffD} hari lalu`;
}

export function tierLabel(tier: string): string {
	if (tier === 'minor') return 'Ringan';
	if (tier === 'major') return 'Berat';
	return 'Sedang';
}

export function buildDraftMessage(
	tone: 'warm' | 'neutral' | 'firm',
	clientName: string,
	summary: string,
	fee: number,
	proposedDeadline: string
): string {
	const feeStr = formatRupiah(fee);
	const dlStr = formatDateDayMonth(proposedDeadline);
	if (tone === 'neutral') {
		return `Halo ${clientName}, menindaklanjuti permintaan tambahan (${summary}), item tersebut berada di luar kesepakatan awal. Estimasi biaya tambahannya ${feeStr} dengan target deadline baru ${dlStr}.`;
	}
	if (tone === 'firm') {
		return `Halo ${clientName}, sesuai kesepakatan awal proyek, permintaan "${summary}" termasuk pekerjaan tambahan (Change Order) di luar kontrak. Biaya tambahan ${feeStr} dan deadline baru ${dlStr} perlu disetujui sebelum pengerjaan dimulai.`;
	}
	return `Halo ${clientName}, karena revisi sudah terpakai dan ada tambahan "${summary}", biayanya ${feeStr} dengan target ${dlStr} ya.`;
}
