import * as v from 'valibot';

/** Uma página de uma lista, como o server a devolve. */
export const pageSchema = <Item extends v.GenericSchema>(item: Item) =>
	v.object({
		items: v.array(item),
		total: v.number(),
		page: v.number(),
		page_size: v.number()
	});

export interface Page<Item> {
	items: Item[];
	total: number;
	page: number;
	page_size: number;
}
