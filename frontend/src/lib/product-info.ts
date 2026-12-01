import { stripHtml } from './seo';
import type { Product, Variant } from './types';

const FALLBACK_CARE =
	'Evita el contacto con perfumes, cremas y agua. Guarda la pieza en su bolsa o estuche y límpiala con un paño suave.';

const FALLBACK_DELIVERY =
	'Envíos a todo el Perú. El costo y el plazo se calculan en el checkout según tu provincia. Si tienes dudas, escríbenos por WhatsApp.';

export function productMaterial(product: Product): string {
	if (product.material?.trim()) {
		return product.material.trim();
	}

	const text = `${product.name} ${stripHtml(product.description)}`.toLowerCase();
	const parts: string[] = [];

	if (text.includes('oro 18') || text.includes('oro 18k')) {
		parts.push('Oro 18k');
	} else if (text.includes('plata 925') || text.includes('plata esterlina')) {
		if (text.includes('baño de oro blanco') || text.includes('banado en oro blanco')) {
			parts.push('Plata 925 con baño de oro blanco');
		} else if (text.includes('baño de oro') || text.includes('banado en oro')) {
			parts.push('Plata 925 con baño de oro');
		} else {
			parts.push('Plata 925');
		}
	} else if (text.includes('acero inoxidable')) {
		parts.push('Acero inoxidable');
	} else if (text.includes('acero')) {
		parts.push('Acero');
	} else if (text.includes('oro')) {
		parts.push('Oro');
	}

	if (text.includes('circonia')) {
		parts.push('circonias 5A');
	}

	if (parts.length === 0) {
		return 'Consulta el material con nuestro equipo por WhatsApp.';
	}
	if (parts.length === 1) {
		return parts[0];
	}
	if (parts[0].includes(' con ')) {
		return `${parts[0]} y ${parts[1]}`;
	}
	return `${parts[0]} con ${parts[1]}`;
}

export function productSizeAndFit(product: Product, variant?: Variant): string {
	if (product.sizeAndFit?.trim()) {
		return product.sizeAndFit.trim();
	}

	if (variant?.size) {
		return `Talla ${variant.size}. Si estás entre dos tallas, elige la mayor. Para anillos, compara el diámetro interior con nuestra guía de tallas; para collares y pulseras, revisa el largo indicado en la ficha.`;
	}

	return 'Este modelo se ofrece en las medidas indicadas en la ficha. Si tienes dudas, escríbenos por WhatsApp y te ayudamos a elegir.';
}

export function productCare(product: Product): string {
	return product.careInstructions?.trim() || FALLBACK_CARE;
}

export function productDelivery(product: Product): string {
	return product.deliveryInfo?.trim() || FALLBACK_DELIVERY;
}

export function reviewDate(value?: string | null): string {
	if (!value) {
		return '';
	}
	const date = new Date(value);
	if (Number.isNaN(date.getTime())) {
		return '';
	}
	return new Intl.DateTimeFormat('es-PE', {
		day: 'numeric',
		month: 'short',
		year: 'numeric',
		timeZone: 'America/Lima'
	}).format(date);
}
