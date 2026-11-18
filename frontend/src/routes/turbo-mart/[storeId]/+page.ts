import { redirect } from '@sveltejs/kit';
export const load = ({ params }: { params: { storeId: string } }) => {
	throw redirect(302, `/restaurants/${params.storeId}`);
};
