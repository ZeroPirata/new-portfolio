// The sample packet at the top of the page. The CRC is really computed:
// pressing a byte flips one bit of it, and the receiver recalculates.
{
  const box = document.getElementById('packet');
  const bytesEl = document.getElementById('packet-bytes');
  const statusEl = document.getElementById('packet-status');
  const restore = document.getElementById('packet-restore');

  const next = document.getElementById('packet-next');
  const photo = document.querySelector('.photo img');
  const canvas = document.querySelector('.photo canvas');
  const ctx = canvas.getContext('2d');
  const still = matchMedia('(prefers-reduced-motion: reduce)');
  const SIZE = canvas.width;
  let photoTimer;

  // The photo arrives with the packet: coarse pixels first, then sharp
  function sharpen(blocks = 10) {
    if (blocks > 80 || still.matches) { canvas.hidden = true; return; }
    ctx.imageSmoothingEnabled = true;
    ctx.drawImage(photo, 0, 0, blocks, blocks);
    ctx.imageSmoothingEnabled = false;
    ctx.drawImage(canvas, 0, 0, blocks, blocks, 0, 0, SIZE, SIZE);
    canvas.hidden = false;
    photoTimer = setTimeout(sharpen, 130, blocks * 2);
  }

  // A corrupted packet leaves rows of the photo out of place
  function tear() {
    const band = SIZE / 20;
    ctx.drawImage(photo, 0, 0, SIZE, SIZE);
    for (let y = 0; y < SIZE; y += band) {
      if (Math.random() > .4) continue;
      const shift = between(-3, 3) * band;
      const k = photo.naturalWidth / SIZE;
      // drawn twice so the row wraps around
      for (const x of [shift, shift - Math.sign(shift) * SIZE])
        ctx.drawImage(photo, 0, y * k, SIZE * k, band * k, x, y, SIZE, band);
    }
    canvas.hidden = false;
  }

  function showPhoto(ok) {
    if (!photo.complete) { photo.addEventListener('load', () => showPhoto(ok), { once: true }); return; }
    if (!photo.naturalWidth) return;
    clearTimeout(photoTimer);
    if (ok) sharpen(); else tear();
  }

  const between = (min, max) => min + Math.floor(Math.random() * (max - min + 1));
  const oneDecimal = (min, max) => (between(min * 10, max * 10) / 10).toFixed(1);
  const pick = list => list[between(0, list.length - 1)];

  // Every message has exactly 16 bytes, to fit the grid
  const messages = [
    () => `temp=${oneDecimal(10, 39)};bat=${between(10, 99)}`,
    () => `volt=${oneDecimal(210, 230)};hz=60`,
    () => `wind=${oneDecimal(10, 60)};dir=${pick(['NE', 'NW', 'SE', 'SW'])}`,
    () => `rain=${oneDecimal(10, 80)};bat=${between(10, 99)}`,
    () => `soil=${between(10, 90)};hum=${oneDecimal(30, 95)}`,
    () => `hp=${between(10, 99)};mana=${between(1, 9)};lv${between(1, 9)}`,
  ];

  let message, original, received, sent;

  // CRC-16/MODBUS: reflected polynomial 0xA001, initial value 0xFFFF
  const crc16 = bytes => bytes.reduce((crc, byte) => {
    crc ^= byte;
    for (let i = 0; i < 8; i++) crc = crc & 1 ? (crc >> 1) ^ 0xA001 : crc >> 1;
    return crc;
  }, 0xFFFF);

  const hex = (n, size) => n.toString(16).toUpperCase().padStart(size, '0');
  const printable = n => (n > 32 && n < 127 ? String.fromCharCode(n) : '?');

  const cell = (tag, top, bottom) => {
    const el = document.createElement(tag);
    const value = document.createElement('b');
    const label = document.createElement('span');
    value.textContent = top;
    label.textContent = bottom;
    el.append(value, label);
    return el;
  };

  const buttons = Array.from({ length: 16 }, (_, i) => {
    const btn = cell('button', '', '');
    btn.type = 'button';
    btn.addEventListener('click', () => {
      received[i] = received[i] === original[i] ? original[i] ^ (1 << (i % 6)) : original[i];
      render();
    });
    return btn;
  });

  // Modbus sends the low byte first
  const crcCells = [cell('div', '', 'CRC'), cell('div', '', 'CRC')];

  function receive() {
    message = pick(messages.filter(m => m !== message)); // never the same kind twice in a row
    original = [...message()].map(c => c.charCodeAt(0));
    received = [...original];
    sent = crc16(original);
    crcCells[0].firstChild.textContent = hex(sent & 0xFF, 2);
    crcCells[1].firstChild.textContent = hex(sent >> 8, 2);
    render();
  }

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
    showPhoto(ok);
    // Replays the trip from the device to the queue
    box.classList.remove('sending');
    box.getBoundingClientRect();
    box.classList.add('sending');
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

  next.addEventListener('click', receive);

  bytesEl.append(...buttons, ...crcCells);
  receive();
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
