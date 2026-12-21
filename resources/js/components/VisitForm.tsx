import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';
import type { Company, Visit } from '@/types/visit';
import CompanyLookup from './CompanyLookup';

const input =
    'mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2.5 text-sm text-gray-900 placeholder:text-gray-400 focus:border-blue-500 focus:ring-3 focus:ring-blue-500/20 focus:outline-none aria-invalid:border-red-500';

function Field({
    label,
    error,
    wide,
    children,
}: {
    label: string;
    error?: string;
    wide?: boolean;
    children: React.ReactNode;
}) {
    return (
        <div className={wide ? 'sm:col-span-2' : undefined}>
            <label className="block text-sm font-medium text-gray-700">
                {label}
                {children}
            </label>
            {error && <p className="mt-1 text-sm text-red-600">{error}</p>}
        </div>
    );
}

function Section({ title, children }: { title: string; children: React.ReactNode }) {
    return (
        <fieldset className="rounded-2xl border border-gray-200 bg-white p-5">
            <legend className="px-2 text-sm font-semibold text-gray-900">{title}</legend>
            <div className="grid gap-4 sm:grid-cols-2">{children}</div>
        </fieldset>
    );
}

type Linked = Pick<
    Company,
    | 'institution'
    | 'work_unit'
    | 'city'
    | 'klpd'
    | 'ring_status'
    | 'pic_name'
    | 'pic_phone'
    | 'pic_position'
    | 'pic_role'
>;

interface Props {
    action: string;
    method: 'post' | 'put';
    visit?: Visit;
    today?: string;
    submitLabel: string;
}

export default function VisitForm({ action, method, visit, today, submitLabel }: Props) {
    const [companyId, setCompanyId] = useState(visit?.company_id ?? '');
    const [linked, setLinked] = useState<Linked>({
        institution: visit?.institution ?? '',
        work_unit: visit?.work_unit ?? '',
        city: visit?.city ?? '',
        klpd: visit?.klpd ?? '',
        ring_status: visit?.ring_status ?? '',
        pic_name: visit?.pic_name ?? '',
        pic_phone: visit?.pic_phone ?? '',
        pic_position: visit?.pic_position ?? '',
        pic_role: visit?.pic_role ?? '',
    });

    const bind = (name: keyof Linked) => ({
        name,
        value: linked[name] ?? '',
        onChange: (event: React.ChangeEvent<HTMLInputElement>) =>
            setLinked((current) => ({ ...current, [name]: event.target.value })),
    });

    const pick = (company: Company) => {
        setCompanyId(company.id);
        setLinked({
            institution: company.institution ?? '',
            work_unit: company.work_unit ?? '',
            city: company.city ?? '',
            klpd: company.klpd ?? '',
            ring_status: company.ring_status ?? '',
            pic_name: company.pic_name ?? '',
            pic_phone: company.pic_phone ?? '',
            pic_position: company.pic_position ?? '',
            pic_role: company.pic_role ?? '',
        });
    };

    return (
        <Form action={action} method={method} className="space-y-5">
            {({ errors, processing }) => (
                <>
                    <input type="hidden" name="company_id" value={companyId} />

                    <Section title="Kunjungan">
                        <Field label="Tanggal kunjungan" error={errors.visit_date}>
                            <input
                                type="date"
                                name="visit_date"
                                required
                                defaultValue={visit?.visit_date ?? today}
                                aria-invalid={Boolean(errors.visit_date)}
                                className={input}
                            />
                        </Field>
                        <Field label="Status kunjungan" error={errors.visit_status}>
                            <input name="visit_status" defaultValue={visit?.visit_status ?? ''} className={input} />
                        </Field>
                        <Field label="Status pasar" error={errors.market_status}>
                            <input name="market_status" defaultValue={visit?.market_status ?? ''} className={input} />
                        </Field>
                        <Field label="Status aktivitas" error={errors.activity_status}>
                            <input
                                name="activity_status"
                                defaultValue={visit?.activity_status ?? ''}
                                className={input}
                            />
                        </Field>
                    </Section>

                    <Section title="Instansi">
                        <div className="sm:col-span-2">
                            <CompanyLookup onPick={pick} />
                            {errors.company_id && <p className="mt-1 text-sm text-red-600">{errors.company_id}</p>}
                        </div>
                        <Field label="Instansi" error={errors.institution}>
                            <input {...bind('institution')} className={input} />
                        </Field>
                        <Field label="Satuan kerja" error={errors.work_unit}>
                            <input {...bind('work_unit')} className={input} />
                        </Field>
                        <Field label="Nama entitas" error={errors.entity_name}>
                            <input name="entity_name" defaultValue={visit?.entity_name ?? ''} className={input} />
                        </Field>
                        <Field label="Kota" error={errors.city}>
                            <input {...bind('city')} className={input} />
                        </Field>
                        <Field label="KLPD" error={errors.klpd}>
                            <input {...bind('klpd')} className={input} />
                        </Field>
                        <Field label="Status ring" error={errors.ring_status}>
                            <input {...bind('ring_status')} className={input} />
                        </Field>
                    </Section>

                    <Section title="PIC (orang yang ditemui)">
                        <Field label="Nama" error={errors.pic_name}>
                            <input {...bind('pic_name')} className={input} />
                        </Field>
                        <Field label="Telepon" error={errors.pic_phone}>
                            <input {...bind('pic_phone')} inputMode="tel" className={input} />
                        </Field>
                        <Field label="Jabatan" error={errors.pic_position}>
                            <input {...bind('pic_position')} className={input} />
                        </Field>
                        <Field label="Peran" error={errors.pic_role}>
                            <input {...bind('pic_role')} className={input} />
                        </Field>
                    </Section>

                    <Section title="Catatan">
                        <Field label="Deskripsi" error={errors.description} wide>
                            <textarea
                                name="description"
                                rows={3}
                                defaultValue={visit?.description ?? ''}
                                className={input}
                            />
                        </Field>
                        <Field label="Tindak lanjut" error={errors.follow_up} wide>
                            <textarea
                                name="follow_up"
                                rows={3}
                                defaultValue={visit?.follow_up ?? ''}
                                className={input}
                            />
                        </Field>
                        <Field label="Jadwal ulang" error={errors.reschedule_date}>
                            <input
                                type="date"
                                name="reschedule_date"
                                defaultValue={visit?.reschedule_date ?? ''}
                                aria-invalid={Boolean(errors.reschedule_date)}
                                className={input}
                            />
                        </Field>
                        <Field label="Catatan jadwal ulang" error={errors.reschedule_note}>
                            <input
                                name="reschedule_note"
                                defaultValue={visit?.reschedule_note ?? ''}
                                className={input}
                            />
                        </Field>
                    </Section>

                    <div className="flex items-center justify-end gap-3">
                        <Link href="/visits" className="text-sm text-gray-600 hover:text-gray-900">
                            Batal
                        </Link>
                        <button
                            type="submit"
                            disabled={processing}
                            className="cursor-pointer rounded-lg bg-blue-600 px-5 py-2.5 text-sm font-semibold text-white transition hover:bg-blue-700 focus-visible:ring-3 focus-visible:ring-blue-500/40 focus-visible:outline-none disabled:cursor-wait disabled:opacity-60"
                        >
                            {processing ? 'Menyimpan…' : submitLabel}
                        </button>
                    </div>
                </>
            )}
        </Form>
    );
}
