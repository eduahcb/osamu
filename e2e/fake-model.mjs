// Um "modelo" previsível, no formato da API da OpenAI. Nenhum teste gasta cota.
import { createServer } from 'node:http';

const tool = (name, args) => ({
	role: 'assistant',
	tool_calls: [{ id: '1', type: 'function', function: { name, arguments: JSON.stringify(args) } }]
});

// O texto tenta injetar HTML, para o teste conferir que a tela o neutraliza.
const plan =
	'# Plano\n\n1. **Criar** o arquivo\n\n<img src=x onerror="window.__xss=1"><script>window.__xss=2</script>';

function reply(body) {
	if (body.includes('"name":"write_artifact"') && !body.includes('saved Plano')) {
		const extra = body.includes('mais detalhe') ? '\n\nCom mais DETALHE.' : '';
		return tool('write_artifact', { content: plan + extra });
	}
	if (body.includes('"name":"write_file"') && !body.includes('"tool_call_id"')) {
		return tool('write_file', { path: 'feito.md', content: 'feito' });
	}
	return { role: 'assistant', content: 'Feito.' };
}

createServer((request, response) => {
	let body = '';
	request.on('data', (chunk) => (body += chunk));
	request.on('end', () => {
		if (request.url === '/health') return response.end('ok');
		// A lista de modelos que o runner anuncia ao server.
		if (request.url === '/models') {
			response.setHeader('Content-Type', 'application/json');
			return response.end(JSON.stringify({ data: [{ id: 'falso' }, { id: 'forte' }] }));
		}
		// Um card "lento" segura a resposta, para dar tempo de cancelar.
		const delay = body.includes('lento') ? 30_000 : 500;
		setTimeout(() => {
			response.setHeader('Content-Type', 'application/json');
			response.end(
				JSON.stringify({
					choices: [{ message: reply(body) }],
					usage: { prompt_tokens: 1000, completion_tokens: 200, total_tokens: 1200 }
				})
			);
		}, delay);
	});
}).listen(5198, '127.0.0.1');
