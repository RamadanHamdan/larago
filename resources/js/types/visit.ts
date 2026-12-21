export interface Visit {
    id: string;
    sales_name: string | null;
    visit_date: string | null;
    visit_number_in_month: number | null;
    company_id: string | null;
    institution: string | null;
    work_unit: string | null;
    entity_name: string | null;
    city: string | null;
    klpd: string | null;
    ring_status: string | null;
    pic_name: string | null;
    pic_phone: string | null;
    pic_position: string | null;
    pic_role: string | null;
    visit_status: string | null;
    market_status: string | null;
    activity_status: string | null;
    description: string | null;
    follow_up: string | null;
    reschedule_date: string | null;
    reschedule_note: string | null;
}

export type Company = Pick<
    Visit,
    | 'institution'
    | 'work_unit'
    | 'city'
    | 'klpd'
    | 'ring_status'
    | 'pic_name'
    | 'pic_phone'
    | 'pic_position'
    | 'pic_role'
> & { id: string };
