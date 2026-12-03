export type PolicySummary = {
	slug: string;
	title: string;
	description: string;
	updated: string;
};

export const policyList: PolicySummary[] = [
	{
		slug: 'privacidad',
		title: 'Política de privacidad',
		description:
			'Cómo Afrodita Joyería recopila, usa y protege los datos personales de sus clientes.',
		updated: '3 de diciembre de 2026'
	},
	{
		slug: 'terminos-y-condiciones',
		title: 'Términos y condiciones',
		description:
			'Condiciones de compra, pagos, envíos, devoluciones y uso del sitio de Afrodita Joyería.',
		updated: '3 de diciembre de 2026'
	},
	{
		slug: 'devoluciones',
		title: 'Política de devoluciones y reembolsos',
		description:
			'Plazos, requisitos y proceso para solicitar una devolución o reembolso en Afrodita Joyería.',
		updated: '3 de diciembre de 2026'
	},
	{
		slug: 'envios',
		title: 'Política de envíos',
		description:
			'Cobertura, costos, plazos y seguimiento de los envíos de Afrodita Joyería en Perú.',
		updated: '3 de diciembre de 2026'
	}
];
