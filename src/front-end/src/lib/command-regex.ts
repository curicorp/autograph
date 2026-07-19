const TEMPLATE_OPEN = '${{';
const TEMPLATE_CLOSE = '}}';
const VALID_IDENTIFIER = /^\.[A-Za-z_][A-Za-z0-9_]*$/;
const VALID_DOUBLE_QUOTED_STRING = /^"(?:[^"\\]|\\.)*"$/;

function findTemplateClose(command: string, startIndex: number): number {
	let inDoubleQuote = false;
	let escaped = false;

	for (let index = startIndex; index < command.length - 1; index++) {
		const character = command[index];

		if (inDoubleQuote) {
			if (escaped) {
				escaped = false;
				continue;
			}

			if (character === '\\') {
				escaped = true;
				continue;
			}

			if (character === '"') {
				inDoubleQuote = false;
			}

			continue;
		}

		if (character === '"') {
			inDoubleQuote = true;
			continue;
		}

		if (character === '}' && command[index + 1] === '}') {
			return index;
		}
	}

	return -1;
}

function tokenizeAction(action: string): string[] | null {
	const tokens: string[] = [];
	let index = 0;

	while (index < action.length) {
		while (index < action.length && /\s/.test(action[index])) {
			index++;
		}

		if (index >= action.length) {
			break;
		}

		if (action[index] === '"') {
			let token = '"';
			index++;
			let escaped = false;

			while (index < action.length) {
				const character = action[index];
				token += character;
				index++;

				if (escaped) {
					escaped = false;
					continue;
				}

				if (character === '\\') {
					escaped = true;
					continue;
				}

				if (character === '"') {
					break;
				}
			}

			if (!VALID_DOUBLE_QUOTED_STRING.test(token)) {
				return null;
			}

			tokens.push(token);
			continue;
		}

		let token = '';
		while (index < action.length && !/\s/.test(action[index])) {
			token += action[index];
			index++;
		}

		tokens.push(token);
	}

	return tokens;
}

function isValidTemplateAction(action: string): boolean {
	const tokens = tokenizeAction(action.trim());
	if (!tokens || tokens.length !== 1) {
		return false;
	}

	const [token] = tokens;
	return VALID_IDENTIFIER.test(token) || VALID_DOUBLE_QUOTED_STRING.test(token);
}

export function isValidCommand(command: string): boolean {
	let cursor = 0;

	while (cursor < command.length) {
		const nextOpen = command.indexOf(TEMPLATE_OPEN, cursor);
		const nextClose = command.indexOf(TEMPLATE_CLOSE, cursor);

		if (nextClose !== -1 && (nextOpen === -1 || nextClose < nextOpen)) {
			return false;
		}

		if (nextOpen === -1) {
			return true;
		}

		const closeIndex = findTemplateClose(command, nextOpen + TEMPLATE_OPEN.length);
		if (closeIndex === -1) {
			return false;
		}

		const action = command.slice(nextOpen + TEMPLATE_OPEN.length, closeIndex).trim();
		if (!isValidTemplateAction(action)) {
			return false;
		}

		cursor = closeIndex + TEMPLATE_CLOSE.length;
	}

	return true;
}
