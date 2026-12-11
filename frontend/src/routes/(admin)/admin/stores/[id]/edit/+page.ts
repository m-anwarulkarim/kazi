import { redirect } from '@sveltejs/kit';

export const load = ({ params }: { params: { id: string } }) => {
	throw redirect(307, `/admin/stores/${params.id}?edit=1`);
};
