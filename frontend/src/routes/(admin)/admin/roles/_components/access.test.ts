import { describe, expect, test } from 'vitest';
import { ADMIN_PERMISSION_MODULES } from '$lib/rbac/admin-permissions';
import { generatePassword, menuAccess, presetPermissions, setMenuAccess } from './access';

const mod = (key: string) => ADMIN_PERMISSION_MODULES.find((m) => m.key === key)!;

describe('menuAccess', () => {
	test('gives a super admin every menu', () => {
		const result = menuAccess({ role: 'super_admin' }, []);
		expect(result.full).toBe(true);
		expect(result.modules).toHaveLength(ADMIN_PERMISSION_MODULES.length);
	});

	test('unions role and direct grants and removes denied menus', () => {
		const result = menuAccess(
			{ role: 'admin', role_ids: ['r1'], direct_permissions: ['catalog.view'], denied_permissions: ['orders.view'] },
			[{ id: 'r1', permissions: ['orders.view', 'riders.*'] }]
		);
		expect(result.full).toBe(false);
		expect(result.modules.map((m) => m.key).sort()).toEqual(['catalog', 'riders']);
	});
});

describe('setMenuAccess', () => {
	test('grants only view when a menu is ticked', () => {
		expect(setMenuAccess([], mod('orders'), true)).toEqual(['orders.view']);
	});

	test('removes every action when a menu is unticked, keeping other menus', () => {
		const next = setMenuAccess(['orders.*', 'catalog.view'], mod('orders'), false);
		expect(next).toEqual(['catalog.view']);
	});

	test('expands a global wildcard before removing one menu', () => {
		const next = setMenuAccess(['*'], mod('orders'), false);
		expect(next).not.toContain('*');
		expect(next).not.toContain('orders.view');
		expect(next).toContain('catalog.view');
	});
});

describe('presetPermissions', () => {
	test('never lets a non-super admin grant what they lack or role management', () => {
		const result = presetPermissions(['*'], false, (p) => p === 'orders.view' || p === 'admin.roles.view');
		expect(result).toEqual(['orders.view']);
	});
});

describe('generatePassword', () => {
	test('has the requested length and all character classes', () => {
		const password = generatePassword(14);
		expect(password).toHaveLength(14);
		expect(password).toMatch(/[A-Z]/);
		expect(password).toMatch(/[a-z]/);
		expect(password).toMatch(/\d/);
		expect(password).toMatch(/[!@#$%&*?]/);
	});
});
