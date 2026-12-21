import { Head, Link, usePage } from '@inertiajs/react';
import Pagination from '@/components/Pagination';
import type { Paginated } from '@/types/pagination';

interface Account {
    id: string;
    full_name: string;
    email: string;
    username: string;
    role: string;
    is_active: boolean;
}

export default function Index({ users }: { users: Paginated<Account> }) {
    const { flash } = usePage();
    const toast = typeof flash.toast === 'string' ? flash.toast : null;

    return (
        <>
            <Head title="Akun" />
            <div className="min-h-screen bg-gray-50">
                <header className="flex items-center justify-between border-b border-gray-200 bg-white px-4 py-3 sm:px-6">
                    <Link href="/dashboard" className="text-lg font-semibold text-gray-900">
                        MabelHub
                    </Link>
                    <Link href="/dashboard" className="text-sm text-gray-600 hover:text-gray-900">
                        ← Dashboard
                    </Link>
                </header>

                <main className="mx-auto max-w-5xl p-4 sm:p-6">
                    <div className="flex items-center justify-between gap-4">
                        <h1 className="text-xl font-semibold text-gray-900">Akun</h1>
                        <Link
                            href="/users/create"
                            className="rounded-lg bg-blue-600 px-3.5 py-2 text-sm font-semibold text-white transition hover:bg-blue-700"
                        >
                            Tambah akun
                        </Link>
                    </div>

                    {toast && (
                        <p role="status" className="mt-4 rounded-lg bg-green-50 px-3 py-2 text-sm text-green-800">
                            {toast}
                        </p>
                    )}

                    <div className="mt-4 overflow-x-auto rounded-xl border border-gray-200 bg-white">
                        <table className="w-full text-left text-sm">
                            <thead className="border-b border-gray-200 bg-gray-50 text-xs text-gray-500 uppercase">
                                <tr>
                                    <th className="px-4 py-3 font-medium">Nama</th>
                                    <th className="px-4 py-3 font-medium">Username</th>
                                    <th className="px-4 py-3 font-medium">Role</th>
                                    <th className="px-4 py-3 font-medium">Status</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-gray-100">
                                {users.data.map((user) => (
                                    <tr key={user.id}>
                                        <td className="px-4 py-3">
                                            <p className="font-medium text-gray-900">{user.full_name}</p>
                                            <p className="text-gray-500">{user.email}</p>
                                        </td>
                                        <td className="px-4 py-3 text-gray-700">{user.username}</td>
                                        <td className="px-4 py-3 text-gray-700">{user.role.replaceAll('_', ' ')}</td>
                                        <td className="px-4 py-3">
                                            <span
                                                className={`rounded-full px-2 py-0.5 text-xs font-medium ${
                                                    user.is_active
                                                        ? 'bg-green-50 text-green-700'
                                                        : 'bg-gray-100 text-gray-600'
                                                }`}
                                            >
                                                {user.is_active ? 'Aktif' : 'Nonaktif'}
                                            </span>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>

                    <div className="mt-4 flex flex-wrap items-center justify-between gap-3">
                        <p className="text-sm text-gray-500">
                            {users.from ?? 0}–{users.to ?? 0} dari {users.total} akun
                        </p>
                        <Pagination links={users.links} />
                    </div>
                </main>
            </div>
        </>
    );
}
