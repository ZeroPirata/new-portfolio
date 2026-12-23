// The sample packet at the top of the page. The CRC is really computed:
// pressing a byte flips one bit of it, and the receiver recalculates.
{
  const box = document.getElementById('packet');
  const bytesEl = document.getElementById('packet-bytes');
  const statusEl = document.getElementById('packet-status');
  const restore = document.getElementById('packet-restore');

  const original = [...'temp=23.4;bat=87'].map(c => c.charCodeAt(0));
  const received = [...original];

  // CRC-16/MODBUS: reflected polynomial 0xA001, initial value 0xFFFF
  const crc16 = bytes => bytes.reduce((crc, byte) => {
    crc ^= byte;
    for (let i = 0; i < 8; i++) crc = crc & 1 ? (crc >> 1) ^ 0xA001 : crc >> 1;
    return crc;
  }, 0xFFFF);

  const hex = (n, size) => n.toString(16).toUpperCase().padStart(size, '0');
  const printable = n => (n > 32 && n < 127 ? String.fromCharCode(n) : '?');
  const sent = crc16(original);

  const cell = (tag, top, bottom) => {
    const el = document.createElement(tag);
    const value = document.createElement('b');
    const label = document.createElement('span');
    value.textContent = top;
    label.textContent = bottom;
    el.append(value, label);
    return el;
  };

  const buttons = original.map((byte, i) => {
    const btn = cell('button', '', '');
    btn.type = 'button';
    btn.addEventListener('click', () => {
      received[i] = received[i] === original[i] ? original[i] ^ (1 << (i % 6)) : original[i];
      render();
    });
    return btn;
  });

  // Modbus sends the low byte first
  const crcCells = [sent & 0xFF, sent >> 8].map(b => cell('div', hex(b, 2), 'CRC'));

  function render() {
    buttons.forEach((btn, i) => {
      const broken = received[i] !== original[i];
      btn.firstChild.textContent = hex(received[i], 2);
      btn.lastChild.textContent = printable(received[i]);
      btn.setAttribute('aria-pressed', broken);
      btn.setAttribute('aria-label', `${box.dataset.byte} ${i + 1}: ${hex(received[i], 2)}`);
    });
    const got = crc16(received);
    const ok = got === sent;
    box.classList.toggle('dropped', !ok);
    statusEl.textContent = ok
      ? box.dataset.ok
      : box.dataset.bad.replace('{sent}', hex(sent, 4)).replace('{got}', hex(got, 4));
    restore.hidden = received.every((b, i) => b === original[i]);
  }

  restore.addEventListener('click', () => {
    original.forEach((b, i) => { received[i] = b; });
    render();
    buttons[0].focus();
  });

  bytesEl.append(...buttons, ...crcCells);
  render();
  box.hidden = false;
}

// Project inventory: the selected slot shows its sheet. Without this script
// every sheet stays visible. Radio inputs give the arrow keys for free.
{
  const inventory = document.getElementById('inventory');
  if (inventory) {
    const slots = [...inventory.querySelectorAll('input')];
    const sheets = [...inventory.querySelectorAll('article')];
    const show = () => slots.forEach((slot, i) => sheets[i].classList.toggle('open', slot.checked));
    inventory.addEventListener('change', show);
    inventory.classList.add('ready');
    show();
  }
}
