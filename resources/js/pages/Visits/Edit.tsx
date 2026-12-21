import { Head } from '@inertiajs/react';
import AppHeader from '@/components/AppHeader';
import VisitForm from '@/components/VisitForm';
import type { Visit } from '@/types/visit';

export default function Edit({ visit }: { visit: Visit }) {
    return (
        <>
            <Head title="Ubah kunjungan" />
            <div className="min-h-screen bg-gray-50">
                <AppHeader back={{ href: '/visits', label: '← Daftar kunjungan' }} />
                <main className="mx-auto max-w-3xl p-4 sm:p-6">
                    <h1 className="mb-5 text-xl font-semibold text-gray-900">Ubah kunjungan</h1>
                    <VisitForm
                        action={`/visits/${visit.id}`}
                        method="put"
                        visit={visit}
                        submitLabel="Simpan perubahan"
                    />
                </main>
            </div>
        </>
    );
}
