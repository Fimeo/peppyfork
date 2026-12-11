export type Role = 'owner' | 'admin' | 'coach' | 'member';

export interface User {
    id: number;
    first_name: string;
    last_name: string;
    email: string;
    role: Role;
    status: string;
    phone: string;
    birthdate: string | null;
    address: string;
    zip: string;
    city: string;
    emergency_contact: string;
    iban_last4: string;
    bic: string;
    iban_holder: string;
    sepa_mandate_at: string | null;
    payment_provider: string;
    payment_customer_ref: string;
    medical_certificate_until: string | null;
    notes: string;
    source: string;
    hourly_rate_cents: number;
    color: string;
    last_login_at: string | null;
    created_at: string;
    subscriptions?: Subscription[];
}

export type WodReveal = 'immediate' | 'day_before' | 'same_day' | 'after_class';

export interface ClassType {
    id: number;
    name: string;
    color: string;
    description: string;
    default_capacity: number;
    default_duration_min: number;
    archived: boolean;
    open_to_trials: boolean;
    wod_reveal: '' | WodReveal;
}

export interface Booking {
    id: number;
    class_id: number;
    user_id: number | null;
    subscription_id: number | null;
    kind: 'member' | 'dropin' | 'trial';
    guest_name: string;
    guest_email: string;
    guest_phone: string;
    status: 'booked' | 'waitlist' | 'cancelled' | 'late_cancel';
    waitlist_position: number | null;
    attendance: 'present' | 'absent' | null;
    forced: boolean;
    price_cents: number;
    paid: boolean;
    created_at: string;
    cancelled_at: string | null;
    checked_in_at: string | null;
    checkin_method: 'qr' | 'geo' | 'desk' | null;
    user?: User;
    class?: ClassSession;
    subscription?: Subscription;
}

export interface ClassSession {
    id: number;
    class_type_id: number;
    template_id: number | null;
    template_day: string | null;
    customized: boolean;
    coach_id: number | null;
    assistant_id: number | null;
    title: string;
    starts_at: string;
    ends_at: string;
    capacity: number;
    notes: string;
    cancelled_at: string | null;
    cancel_reason: string;
    class_type?: ClassType;
    coach?: User;
    assistant?: User;
    bookings?: Booking[];
    bookings_count?: number;
}

export interface ScheduleTemplate {
    id: number;
    class_type_id: number;
    weekday: number;
    start_time: string;
    duration_min: number;
    capacity: number;
    coach_id: number | null;
    active: boolean;
    class_type?: ClassType;
    coach?: User;
}

export interface WorkoutBlock {
    title: string;
    kind: string;
    format?: string;
    time_cap_min?: number | null;
    content: string;
}

export type WorkoutVisibility = 'draft' | 'coaches' | 'members';

export interface Workout {
    id: number;
    date: string;
    class_type_id: number | null;
    class_id: number | null;
    title: string;
    focus: string;
    blocks: WorkoutBlock[] | null;
    coach_notes: string;
    visibility: WorkoutVisibility;
    author_id: number | null;
    score_type: ScoreType | null;
    exercise_id: number | null;
    author?: User;
    class_type?: ClassType;
    class?: ClassSession;
}

export interface Offer {
    id: number;
    name: string;
    kind: 'membership' | 'pack' | 'trial' | 'dropin';
    description: string;
    price_cents: number;
    registration_fee_cents: number;
    max_sessions: number | null;
    quota_period: 'week' | 'month';
    max_future_bookings: number | null;
    show_workout: boolean;
    show_attendees: boolean;
    sessions_count: number | null;
    validity_days: number | null;
    commitment_months: number;
    active: boolean;
    sold_online: boolean;
    position: number;
    subscriptions_count?: number;
    replaced_by_id: number | null;
}

export interface PromoCode {
    id: number;
    code: string;
    description: string;
    discount_kind: 'percent' | 'amount';
    discount_value: number;
    starts_on: string | null;
    ends_on: string | null;
    max_uses: number | null;
    once_per_member: boolean;
    first_subscription_only: boolean;
    offer_ids: number[];
    active: boolean;
    subscriptions_count?: number;
}

export interface Subscription {
    id: number;
    user_id: number;
    offer_id: number;
    status: 'pending' | 'active' | 'paused' | 'past_due' | 'cancelled' | 'expired';
    start_date: string;
    end_date: string | null;
    commitment_until: string | null;
    sessions_left: number | null;
    price_cents: number;
    registration_fee_cents: number;
    payment_method: string;
    payment_provider: string;
    provider_subscription_ref: string;
    billing_anchor: 'anniversary' | 'first_of_month';
    checkout_url: string;
    paused_from: string | null;
    paused_until: string | null;
    notes: string;
    promo_code_id: number | null;
    discount_cents: number;
    user?: User;
    offer?: Offer;
}

export interface Payment {
    id: number;
    user_id: number | null;
    subscription_id: number | null;
    sale_id: number | null;
    label: string;
    amount_cents: number;
    status: 'pending' | 'paid' | 'failed' | 'refunded' | 'cancelled';
    method: string;
    provider: string;
    provider_ref: string;
    due_date: string | null;
    paid_at: string | null;
    failure_reason: string;
    failed_at: string | null;
    dunning_stage: number;
    created_at: string;
    user?: User;
    invoices?: Invoice[];
}

export interface InvoiceLine {
    label: string;
    quantity: number;
    unit_incl_cents: number;
    vat_rate: number;
    total_excl_cents: number;
    total_vat_cents: number;
    total_incl_cents: number;
}

export interface Invoice {
    id: number;
    kind: 'invoice' | 'credit_note';
    number: string;
    payment_id: number | null;
    credited_invoice_id: number | null;
    user_id: number | null;
    issued_at: string;
    customer_name: string;
    customer_email: string;
    lines: InvoiceLine[];
    total_excl_cents: number;
    total_vat_cents: number;
    total_incl_cents: number;
    payment_method: string;
    reason: string;
    credited_invoice?: Invoice;
}

export interface DunningStep {
    days: number;
    template: string;
}

export interface Product {
    id: number;
    name: string;
    category: string;
    sku: string;
    price_cents: number;
    cost_cents: number;
    stock: number;
    low_stock_threshold: number;
    active: boolean;
    track_stock: boolean;
    archived_at: string | null;
}

export interface SaleItem {
    id: number;
    product_id: number;
    name: string;
    quantity: number;
    unit_price_cents: number;
}

export interface Sale {
    id: number;
    user_id: number | null;
    customer_name: string;
    total_cents: number;
    payment_method: string;
    status: 'paid' | 'cancelled';
    note: string;
    created_at: string;
    items?: SaleItem[];
    seller?: User;
    user?: User;
    payment?: Payment;
}

export interface StockMovement {
    id: number;
    product_id: number;
    delta: number;
    reason: string;
    note: string;
    created_at: string;
    product?: Product;
    author?: User;
}

export interface FeedPost {
    id: number;
    title: string;
    body: string;
    pinned: boolean;
    published: boolean;
    notify_members: boolean;
    audience: FeedAudience;
    class_id: number | null;
    created_at: string;
    author?: User;
    class?: ClassSession;
}

export type FeedAudience = 'active' | 'class' | 'all' | 'former';

export interface EmailTemplate {
    id: number;
    key: string;
    subject: string;
    body: string;
    enabled: boolean;
}

export interface SentEmail {
    id: number;
    user_id: number | null;
    to_email: string;
    template_key: string;
    subject: string;
    body: string;
    status: string;
    error: string;
    sent_at: string | null;
    created_at: string;
}

export interface ReminderRule {
    id: number;
    name: string;
    kind: 'inactive' | 'frequency_drop' | 'expiring' | 'trial_followup' | 'birthday';
    days: number;
    drop_percent: number;
    cooldown_days: number;
    template_key: string;
    active: boolean;
    last_run_at: string | null;
}

export interface Change {
    old: unknown;
    new: unknown;
}

export interface AuditLog {
    id: number;
    actor_id: number | null;
    action: string;
    entity_type: string;
    entity_id: number | null;
    summary: string;
    changes: Record<string, Change> | null;
    created_at: string;
    actor?: User;
}

export interface CoachTimeEntry {
    id: number;
    coach_id: number;
    date: string;
    minutes: number;
    kind: string;
    note: string;
    coach?: User;
}

export interface CoachHours {
    coach: User;
    classes: number;
    class_minutes: number;
    other_minutes: number;
    total_minutes: number;
    amount_cents: number;
    attendees: number;
    average_fill_pc: number;
}

export interface Paginated<T> {
    data: T[];
    current_page: number;
    last_page: number;
    total: number;
    per_page: number;
    from: number | null;
    to: number | null;
    next_page_url: string | null;
    prev_page_url: string | null;
}

export interface BoxSettings {
    legal_name: string;
    legal_form: string;
    siret: string;
    vat_number: string;
    vat_exempt: boolean;
    vat_rate_services: number;
    vat_rate_goods: number;
    invoice_footer: string;
    invoice_email: boolean;
    dunning_steps: DunningStep[];
    dunning_suspend_days: number;
    primary_color: string;
    secondary_color: string;
    id: number;
    name: string;
    description: string;
    address: string;
    zip: string;
    city: string;
    phone: string;
    email: string;
    website: string;
    instagram: string;
    logo_path: string;
    timezone: string;
    booking_window_days: number;
    cancellation_hours: number;
    booking_closes_minutes: number;
    wod_reveal: WodReveal;
    planning_publication: 'rolling' | 'weekly';
    planning_visible_days: number;
    planning_publish_weekday: number;
    planning_publish_time: string;
    billing_anchor: 'anniversary' | 'first_of_month';
    waitlist_enabled: boolean;
    late_cancel_uses_session: boolean;
    no_show_uses_session: boolean;
    checkin_required: boolean;
    no_show_fee_cents: number;
    no_show_ban_after: number;
    no_show_ban_window_days: number;
    no_show_ban_days: number;
    dropin_price_cents: number;
    trial_price_cents: number;
    trials_per_person: number;
    notifications: Record<string, boolean>;
    checkin_qr: boolean;
    checkin_geo: boolean;
    latitude: number | null;
    longitude: number | null;
    checkin_radius_m: number;
    checkin_opens_minutes: number;
    checkin_closes_minutes: number;
}

export interface BoxTheme {
    primary: string;
    primary_ink: string;
    primary_text: string;
    secondary: string;
}

// Optional features a box turns on one by one (features/features.go), beyond the core...
export type Feature =
    | 'programming'
    | 'performances'
    | 'checkin'
    | 'gallery'
    | 'feed'
    | 'shop'
    | 'online_sales'
    | 'prospects'
    | 'invoices'
    | 'dunning'
    | 'no_shows'
    | 'member_notes'
    | 'tasks'
    | 'statistics'
    | 'reminders'
    | 'time_tracking'
    | 'member_api'
    | 'login_codes';

export interface SharedProps {
    name: string;
    status: string | null;
    online_payments: { enabled: boolean; label: string };
    auth: {
        user: {
            id: number;
            first_name: string;
            last_name: string;
            email: string;
            role: Role;
            is_admin: boolean;
        } | null;
    };
    box: { name: string; logo_url: string; checkin: boolean } | null;
    theme?: BoxTheme;
    tasks_due?: number;
    features?: Partial<Record<Feature, boolean>>;
    [key: string]: unknown;
}

export interface Membership {
    subscription: Subscription | null;
    used: number;
    upcoming: number;
    show_workout: boolean;
    show_attendees: boolean;
    no_shows: number;
    no_show_window_days: number;
    no_show_ban_after: number;
    banned_until: string | null;
    suspension: string;
}

export interface BookingRules {
    booking_window_days: number;
    booking_closes_minutes: number;
    cancellation_hours: number;
    waitlist_enabled: boolean;
}

export type ScoreType = 'load' | 'time' | 'reps' | 'distance' | 'rounds_reps' | 'calories';

export type ExerciseCategory = 'weightlifting' | 'strength' | 'gymnastics' | 'cardio' | 'benchmark' | 'other';

export interface Exercise {
    id: number;
    name: string;
    category: ExerciseCategory;
    score_type: ScoreType;
    description: string;
    archived: boolean;
    author_id: number | null;
    performances_count?: number;
}

export interface WorkoutTemplate {
    id: number;
    name: string;
    category: 'girls' | 'heroes' | 'strength' | 'box';
    focus: string;
    blocks: WorkoutBlock[];
    score_type: ScoreType | null;
    exercise_id: number | null;
    author_id: number | null;
}

export interface Performance {
    id: number;
    user_id: number;
    exercise_id: number | null;
    workout_id: number | null;
    date: string;
    score_type: ScoreType;
    value: number;
    reps: number;
    rx: boolean;
    note: string;
    entered_by_id: number | null;
    is_record: boolean;
    created_at: string;
    exercise?: Exercise;
    workout?: Workout;
    entered_by?: User;
}

export interface LeaderboardEntry {
    rank: number;
    name: string;
    score_type: ScoreType;
    value: number;
    reps: number;
    rx: boolean;
    mine: boolean;
}

export type MediaVisibility = 'members' | 'staff';

export interface MediaTag {
    id: number;
    user_id: number;
    name: string;
}

export interface MediaItem {
    id: number;
    kind: 'photo';
    mime: string;
    url: string;
    thumb_url: string;
    width: number | null;
    height: number | null;
    caption: string;
    date: string;
    class_id: number | null;
    workout_id: number | null;
    class_type_id: number | null;
    class_type: ClassType | null;
    starts_at: string | null;
    class_title: string;
    visibility: MediaVisibility;
    position: number;
    tags: MediaTag[];
    uploaded_by_id: number | null;
    uploaded_by: User | null;
    can_delete: boolean;
    created_at: string;
}

export interface TaggablePerson {
    id: number;
    name: string;
    booked: boolean;
}

export interface NoShow {
    id: number;
    booking_id: number;
    user_id: number;
    class_id: number;
    occurred_at: string;
    source: 'staff' | 'checkin';
    session_used: boolean;
    payment_id: number | null;
    banned_until: string | null;
    waived_at: string | null;
    waived_by_id: number | null;
    waive_reason: string;
    class?: ClassSession;
    payment?: Payment;
    waived_by?: User;
}

export interface MemberNote {
    id: number;
    member_id: number;
    author_id: number | null;
    body: string;
    pinned: boolean;
    visibility: 'team' | 'managers';
    created_at: string;
    updated_at: string;
    author?: User;
}

export interface StaffTask {
    id: number;
    title: string;
    description: string;
    due_on: string | null;
    assignee_id: number | null;
    member_id: number | null;
    status: 'todo' | 'done';
    done_at: string | null;
    done_by_id: number | null;
    created_by_id: number | null;
    auto_key: string | null;
    created_at: string;
    assignee?: User;
    member?: User;
    created_by?: User;
    done_by?: User;
}
