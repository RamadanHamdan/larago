import { Head } from '@inertiajs/react';
import AppHeader from '@/components/AppHeader';
import VisitForm from '@/components/VisitForm';

export default function Create({ today }: { today: string }) {
    return (
        <>
            <Head title="Catat kunjungan" />
            <div className="min-h-screen bg-gray-50">
                <AppHeader back={{ href: '/visits', label: '← Daftar kunjungan' }} />
                <main className="mx-auto max-w-3xl p-4 sm:p-6">
                    <h1 className="mb-5 text-xl font-semibold text-gray-900">Catat kunjungan</h1>
                    <VisitForm action="/visits" method="post" today={today} submitLabel="Simpan kunjungan" />
                </main>
            </div>
        </>
    );
}
