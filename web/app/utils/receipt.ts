export function generateReceiptMsg(data: CheckoutResponse): string {
  const date = new Date(data.created_at).toLocaleString('id-ID', {
    dateStyle: 'long',
    timeStyle: 'short',
  })

  const paymentMethod = data.payment_method

  const operationItems = data.items.filter((item) => item.item_type === 'operation') ?? []
  const sparepartItems = data.items.filter((item) => item.item_type === 'sparepart') ?? []

  const items = [
    ...operationItems.map((item) => ({
      name: item.name,
      qty: item.qty,
      price: item.unit_price,
    })),
    ...sparepartItems.map((item) => ({
      name: item.name,
      qty: item.qty,
      price: item.unit_price,
    })),
  ]

  const itemMessages = items.map((item, index) => {
    const subtotal = item.qty * item.price

    return [
      `${index + 1}. ${item.name}`,
      `   ${item.qty} x Rp ${item.price.toLocaleString('id-ID')}`,
      `   Subtotal: Rp ${subtotal.toLocaleString('id-ID')}`,
    ].join('\n')
  })

  return [
    '*AMIGO MOTOR - BON TRANSAKSI*',
    '',
    `Tanggal: ${date}`,
    `Pembayaran: ${paymentMethod}`,
    '',
    '*Daftar Item:*',
    ...itemMessages,
  ].join('\n')
}
