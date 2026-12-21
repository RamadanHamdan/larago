import { Form, Head, Link, usePage } from '@inertiajs/react';
import AppHeader from '@/components/AppHeader';
import Pagination from '@/components/Pagination';
import type { Paginated } from '@/types/pagination';
import type { Visit } from '@/types/visit';

interface Props {
    visits: Paginated<Visit>;
    filters: { q: string; from: string | null; to: string | null };
    editable: string[];
    canCreate: boolean;
    showSales: boolean;
}

const field =
    'rounded-lg border border-gray-300 bg-white px-3 py-2 text-sm focus:border-blue-500 focus:ring-3 focus:ring-blue-500/20 focus:outline-none';

const formatDate = (value: string | null) =>
    value
        ? new Date(`${value}T00:00:00`).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' })
        : '–';

export default function Index({ visits, filters, editable, canCreate, showSales }: Props) {
    const { flash } = usePage();
    const toast = typeof flash.toast === 'string' ? flash.toast : null;

    return (
        <>
            <Head title="Kunjungan" />
            <div className="min-h-screen bg-gray-50">
                <AppHeader back={{ href: '/dashboard', label: '← Dashboard' }} />

                <main className="mx-auto max-w-6xl p-4 sm:p-6">
                    <div className="flex items-center justify-between gap-4">
                        <h1 className="text-xl font-semibold text-gray-900">Kunjungan</h1>
                        {canCreate && (
                            <Link
                                href="/visits/create"
                                className="rounded-lg bg-blue-600 px-3.5 py-2 text-sm font-semibold text-white transition hover:bg-blue-700"
                            >
                                Catat kunjungan
                            </Link>
                        )}
                    </div>

                    {toast && (
                        <p role="status" className="mt-4 rounded-lg bg-green-50 px-3 py-2 text-sm text-green-800">
                            {toast}
                        </p>
                    )}

                    <Form action="/visits" method="get" className="mt-4 flex flex-wrap items-end gap-3">
                        <input
                            type="search"
                            name="q"
                            defaultValue={filters.q}
                            placeholder="Cari instansi atau sales"
                            aria-label="Cari"
                            className={`${field} min-w-56 flex-1`}
                        />
                        <label className="text-xs text-gray-500">
                            Dari
                            <input
                                type="date"
                                name="from"
                                defaultValue={filters.from ?? ''}
                                className={`${field} mt-1 block`}
                            />
                        </label>
                        <label className="text-xs text-gray-500">
                            Sampai
                            <input
                                type="date"
                                name="to"
                                defaultValue={filters.to ?? ''}
                                className={`${field} mt-1 block`}
                            />
                        </label>
                        <button
                            type="submit"
                            className="cursor-pointer rounded-lg border border-gray-300 bg-white px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50"
                        >
                            Terapkan
                        </button>
                        {(filters.q || filters.from || filters.to) && (
                            <Link href="/visits" className="py-2 text-sm text-gray-500 hover:text-gray-900">
                                Reset
                            </Link>
                        )}
                    </Form>

                    <div className="mt-4 overflow-x-auto rounded-xl border border-gray-200 bg-white">
                        <table className="w-full text-left text-sm">
                            <thead className="border-b border-gray-200 bg-gray-50 text-xs text-gray-500 uppercase">
                                <tr>
                                    <th className="px-4 py-3 font-medium">Tanggal</th>
                                    {showSales && <th className="px-4 py-3 font-medium">Sales</th>}
                                    <th className="px-4 py-3 font-medium">Instansi</th>
                                    <th className="px-4 py-3 font-medium">PIC</th>
                                    <th className="px-4 py-3 font-medium">Status</th>
                                    <th className="px-4 py-3" />
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-gray-100">
                                {visits.data.length === 0 && (
                                    <tr>
                                        <td colSpan={6} className="px-4 py-8 text-center text-gray-500">
                                            Belum ada kunjungan.
                                        </td>
                                    </tr>
                                )}
                                {visits.data.map((visit) => (
                                    <tr key={visit.id} className="align-top">
                                        <td className="px-4 py-3 whitespace-nowrap">
                                            <p className="font-medium text-gray-900">{formatDate(visit.visit_date)}</p>
                                            {visit.visit_number_in_month && (
                                                <p className="text-xs text-gray-500">
                                                    Kunjungan ke-{visit.visit_number_in_month} bulan ini
                                                </p>
                                            )}
                                        </td>
                                        {showSales && <td className="px-4 py-3 text-gray-700">{visit.sales_name}</td>}
                                        <td className="px-4 py-3">
                                            <p className="font-medium text-gray-900">{visit.institution ?? '–'}</p>
                                            <p className="text-gray-500">
                                                {[visit.work_unit, visit.city].filter(Boolean).join(' · ')}
                                            </p>
                                        </td>
                                        <td className="px-4 py-3">
                                            <p className="text-gray-900">{visit.pic_name ?? '–'}</p>
                                            <p className="text-gray-500">{visit.pic_phone}</p>
                                        </td>
                                        <td className="px-4 py-3 text-gray-700">{visit.visit_status ?? '–'}</td>
                                        <td className="px-4 py-3 text-right whitespace-nowrap">
                                            {editable.includes(visit.id) && (
                                                <div className="flex items-center justify-end gap-3">
                                                    <Link
                                                        href={`/visits/${visit.id}/edit`}
                                                        className="text-blue-600 hover:text-blue-800"
                                                    >
                                                        Ubah
                                                    </Link>
                                                    <Form
                                                        action={`/visits/${visit.id}`}
                                                        method="delete"
                                                        onBefore={() => confirm('Hapus kunjungan ini?')}
                                                    >
                                                        <button
                                                            type="submit"
                                                            className="cursor-pointer text-red-600 hover:text-red-800"
                                                        >
                                                            Hapus
                                                        </button>
                                                    </Form>
                                                </div>
                                            )}
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>

                    <div className="mt-4 flex flex-wrap items-center justify-between gap-3">
                        <p className="text-sm text-gray-500">
                            {visits.from ?? 0}–{visits.to ?? 0} dari {visits.total} kunjungan
                        </p>
                        <Pagination links={visits.links} />
                    </div>
                </main>
            </div>
        </>
    );
}
