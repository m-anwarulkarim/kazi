export interface AdminRole {
	id: string;
	name: string;
	display_name: string;
	description?: string;
	permissions: string[];
	is_system: boolean;
}

export interface AdminUser {
	id: string;
	full_name: string;
	email: string;
	phone: string;
	role: string;
	status: string;
	role_id?: string | null;
	role_ids?: string[];
	role_display?: string | null;
	direct_permissions?: string[];
	denied_permissions?: string[];
	scoped_country_ids?: string[];
	is_global_scope?: boolean;
	last_login_at?: string | null;
}

export interface ActivityRow {
	id: string;
	action: string;
	new_value: string;
	created_at: string;
	actor_name: string;
	actor_email: string;
}
