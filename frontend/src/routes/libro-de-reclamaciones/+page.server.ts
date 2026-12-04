import { fail } from '@sveltejs/kit';
import { ApiError, createComplaint, type ComplaintInput } from '$lib/api';
import type { Actions } from './$types';

const IDENTIFICATION_TYPES = new Set(['dni', 'ce', 'passport']);
const GOOD_TYPES = new Set(['product', 'service']);
const CLAIM_TYPES = new Set(['claim', 'complaint']);

function text(data: FormData, key: string): string {
	return String(data.get(key) ?? '').trim();
}

function validDocument(value: string): boolean {
	return /^(\d{8}|\d{11})$/.test(value);
}

function validate(input: ComplaintInput): Record<string, string> {
	const errors: Record<string, string> = {};

	if (!input.customerName) errors.customerName = 'Ingresa el nombre.';
	if (!input.customerFatherLastName) errors.customerFatherLastName = 'Ingresa el apellido paterno.';
	if (!input.customerMotherLastName) errors.customerMotherLastName = 'Ingresa el apellido materno.';
	if (!IDENTIFICATION_TYPES.has(input.customerIdentificationType)) {
		errors.customerIdentificationType = 'Selecciona el tipo de documento.';
	}
	if (!validDocument(input.customerIdentificationNumber)) {
		errors.customerIdentificationNumber = 'Ingresa un DNI de 8 dígitos o CE de 11 dígitos.';
	}
	if (!input.customerAddress) errors.customerAddress = 'Ingresa la dirección.';
	if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(input.customerEmail)) {
		errors.customerEmail = 'Ingresa un correo válido.';
	}
	if (!input.customerPhone) errors.customerPhone = 'Ingresa el teléfono.';
	if (!input.reclaimedAmount) errors.reclaimedAmount = 'Ingresa el monto reclamado.';
	if (!GOOD_TYPES.has(input.contractedGoodType)) {
		errors.contractedGoodType = 'Selecciona el tipo de bien.';
	}
	if (input.description.length < 10 || input.description.length > 1000) {
		errors.description = 'La descripción debe tener entre 10 y 1000 caracteres.';
	}
	if (!CLAIM_TYPES.has(input.claimType)) errors.claimType = 'Selecciona el tipo de reclamo.';
	if (input.claimDetail.length < 10 || input.claimDetail.length > 1000) {
		errors.claimDetail = 'El detalle debe tener entre 10 y 1000 caracteres.';
	}
	if (input.claimOrden.length < 10 || input.claimOrden.length > 1000) {
		errors.claimOrden = 'La solicitud debe tener entre 10 y 1000 caracteres.';
	}

	if (input.guardianEmail && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(input.guardianEmail)) {
		errors.guardianEmail = 'Ingresa un correo válido para el tutor.';
	}
	if (input.guardianIdentificationNumber && !validDocument(input.guardianIdentificationNumber)) {
		errors.guardianIdentificationNumber = 'Ingresa un documento válido para el tutor.';
	}

	return errors;
}

export const actions: Actions = {
	default: async ({ request }) => {
		const data = await request.formData();
		const input: ComplaintInput = {
			customerName: text(data, 'customerName'),
			customerFatherLastName: text(data, 'customerFatherLastName'),
			customerMotherLastName: text(data, 'customerMotherLastName'),
			customerIdentificationType: text(data, 'customerIdentificationType') || 'dni',
			customerIdentificationNumber: text(data, 'customerIdentificationNumber'),
			customerAddress: text(data, 'customerAddress'),
			customerEmail: text(data, 'customerEmail'),
			customerPhone: text(data, 'customerPhone'),
			guardianFullname: text(data, 'guardianFullname'),
			guardianIdentificationType: text(data, 'guardianIdentificationType'),
			guardianIdentificationNumber: text(data, 'guardianIdentificationNumber'),
			guardianEmail: text(data, 'guardianEmail'),
			guardianPhone: text(data, 'guardianPhone'),
			guardianAddress: text(data, 'guardianAddress'),
			reclaimedAmount: text(data, 'reclaimedAmount'),
			contractedGoodType: text(data, 'contractedGoodType') || 'product',
			description: text(data, 'description'),
			claimType: text(data, 'claimType') || 'claim',
			claimDetail: text(data, 'claimDetail'),
			claimOrden: text(data, 'claimOrden')
		};

		const errors = validate(input);
		if (Object.keys(errors).length > 0) {
			return fail(400, { errors, values: input });
		}

		try {
			const result = await createComplaint(input);
			return { success: true, uuid: result.uuid };
		} catch (error) {
			if (error instanceof ApiError) {
				return fail(error.status === 400 ? 400 : 502, {
					errors: { ...error.fields, form: error.message },
					values: input
				});
			}
			return fail(502, {
				errors: { form: 'No pudimos registrar el reclamo. Inténtalo de nuevo.' },
				values: input
			});
		}
	}
};
