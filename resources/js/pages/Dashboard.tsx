import { Form, Head, Link } from '@inertiajs/react';

interface Props {
    user: {
        full_name: string;
        role: string;
    };
    canManageUsers: boolean;
    canViewVisits: boolean;
}

const menuLink =
    'rounded-lg border border-gray-300 bg-white px-4 py-2.5 text-sm font-medium text-gray-700 transition hover:border-blue-300 hover:text-blue-700';

export default function Dashboard({ user, canManageUsers, canViewVisits }: Props) {
    return (
        <>
            <Head title="Dashboard" />
            <div className="min-h-screen bg-gray-50">
                <header className="flex items-center justify-between gap-4 border-b border-gray-200 bg-white px-4 py-3 sm:px-6">
                    <span className="text-lg font-semibold text-gray-900">CRM</span>
                    <div className="flex items-center gap-4">
                        <div className="text-right">
                            <p className="text-sm font-medium text-gray-900">{user.full_name}</p>
                            <p className="text-xs text-gray-500">{user.role.replaceAll('_', ' ')}</p>
                        </div>
                        <Form action="/logout" method="post">
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="cursor-pointer rounded-lg border border-gray-300 px-3 py-1.5 text-sm font-medium text-gray-700 transition hover:border-red-300 hover:bg-red-50 hover:text-red-700 focus-visible:ring-3 focus-visible:ring-red-500/30 focus-visible:outline-none disabled:cursor-wait disabled:opacity-60"
                                >
                                    {processing ? 'Keluar…' : 'Keluar'}
                                </button>
                            )}
                        </Form>
                    </div>
                </header>
                <main className="p-4 sm:p-6">
                    <h1 className="text-xl font-semibold text-gray-900">Dashboard</h1>
                    <p className="mt-1 text-sm text-gray-500">Selamat datang, {user.full_name}.</p>
                    <div className="mt-6 flex flex-wrap gap-3">
                        {canViewVisits && (
                            <Link href="/visits" className={menuLink}>
                                Kunjungan
                            </Link>
                        )}
                        {canManageUsers && (
                            <Link href="/users" className={menuLink}>
                                Kelola akun
                            </Link>
                        )}
                    </div>
                </main>
            </div>
        </>
    );
}
