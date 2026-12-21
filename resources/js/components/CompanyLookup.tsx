import { useEffect, useState } from 'react';
import type { Company } from '@/types/visit';

interface Props {
    onPick: (company: Company) => void;
}

export default function CompanyLookup({ onPick }: Props) {
    const [text, setText] = useState('');
    const [results, setResults] = useState<Company[] | null>(null);

    useEffect(() => {
        if (text.trim().length < 2) {
            setResults(null);
            return;
        }

        const controller = new AbortController();
        const timer = setTimeout(() => {
            fetch(`/companies/lookup?q=${encodeURIComponent(text.trim())}`, {
                headers: { Accept: 'application/json' },
                signal: controller.signal,
            })
                .then((response) => (response.ok ? response.json() : []))
                .then(setResults)
                .catch(() => {});
        }, 300);

        return () => {
            clearTimeout(timer);
            controller.abort();
        };
    }, [text]);

    return (
        <div className="relative">
            <label className="block text-sm font-medium text-gray-700">
                Cari instansi terdaftar (opsional)
                <input
                    type="search"
                    value={text}
                    onChange={(event) => setText(event.target.value)}
                    placeholder="Ketik minimal 2 huruf"
                    className="mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2.5 text-sm focus:border-blue-500 focus:ring-3 focus:ring-blue-500/20 focus:outline-none"
                />
            </label>
            {results && (
                <ul className="absolute z-10 mt-1 max-h-64 w-full overflow-auto rounded-lg border border-gray-200 bg-white shadow-lg">
                    {results.length === 0 && <li className="px-3 py-2 text-sm text-gray-500">Tidak ditemukan.</li>}
                    {results.map((company) => (
                        <li key={company.id}>
                            <button
                                type="button"
                                onClick={() => {
                                    onPick(company);
                                    setText('');
                                    setResults(null);
                                }}
                                className="w-full cursor-pointer px-3 py-2 text-left text-sm hover:bg-blue-50"
                            >
                                <span className="font-medium text-gray-900">{company.institution}</span>
                                <span className="block text-gray-500">
                                    {[company.work_unit, company.city].filter(Boolean).join(' · ')}
                                </span>
                            </button>
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
}
