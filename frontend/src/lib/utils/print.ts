export function printContent(html: string, title = 'KAZI SuperApp') {
	const win = window.open('', '_blank', 'width=350,height=600');
	if (!win) return;

	win.document.write(`<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<title>${title}</title>
<style>
	@page {
		size: 80mm auto;
		margin: 0;
	}
	* {
		box-sizing: border-box;
		margin: 0;
		padding: 0;
	}
	body {
		font-family: 'Noto Sans Bengali', 'Hind Siliguri', 'SolaimanLipi', sans-serif;
		font-size: 12px;
		line-height: 1.4;
		color: #000;
		width: 72mm;
		padding: 3mm;
		background: #fff;
	}
	.center { text-align: center; }
	.bold { font-weight: 700; }
	.big { font-size: 16px; font-weight: 900; }
	.small { font-size: 10px; color: #555; }
	.mono { font-family: 'Courier New', monospace; }
	.divider {
		border: none;
		border-top: 1px dashed #999;
		margin: 4px 0;
	}
	.row {
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
		gap: 4px;
	}
	.row .left { flex: 1; }
	.row .right { text-align: right; white-space: nowrap; }
	.item-row {
		display: flex;
		justify-content: space-between;
		padding: 2px 0;
	}
	.item-name { flex: 1; font-weight: 600; }
	.item-qty { width: 30px; text-align: center; font-weight: 700; }
	.item-price { width: 60px; text-align: right; font-family: 'Courier New', monospace; }
	.total-row {
		display: flex;
		justify-content: space-between;
		font-weight: 900;
		font-size: 14px;
		padding: 4px 0;
	}
	.notes {
		font-style: italic;
		font-size: 10px;
		color: #666;
		padding-left: 30px;
	}
	.pin-box {
		border: 2px solid #000;
		padding: 4px 8px;
		text-align: center;
		font-size: 20px;
		font-weight: 900;
		letter-spacing: 4px;
		font-family: 'Courier New', monospace;
		margin: 4px auto;
		display: inline-block;
	}
	.footer {
		text-align: center;
		font-size: 10px;
		color: #888;
		margin-top: 6px;
	}
	@media print {
		body { width: 72mm; padding: 2mm; }
	}
	@media screen {
		body {
			max-width: 320px;
			margin: 10px auto;
			border: 1px solid #ddd;
			padding: 12px;
		}
	}
</style>
</head>
<body>${html}</body>
</html>`);

	win.document.close();
	setTimeout(() => {
		win.print();
		setTimeout(() => win.close(), 500);
	}, 300);
}
