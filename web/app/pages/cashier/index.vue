<script setup lang="ts">
import { useCartStore } from '~/stores/cart.store'

definePageMeta({
  alias: ['/'],
  middleware: ['auth'],
})

const cart = useCartStore()
const toast = useToast()

const operationQuery = ref('')
const sparepartQuery = ref('')

const {
  data: operations,
  pending: operationPending,
  error: operationError,
  refresh: refreshOperation,
} = useFetch<Operation[]>('/api/operations', {
  key: 'operations',
  default: () => [],
  query: computed(() => ({
    search: sparepartQuery.value.trim() || undefined,
  })),
  watch: false,
})

const searchOperation = debounce(() => {
  refreshOperation()
}, 500)

watch(operationQuery, () => {
  searchOperation()
})

const {
  data: spareparts,
  pending: sparepartPending,
  error: sparepartError,
  refresh: refreshSparepart,
} = useFetch<Sparepart[]>('/api/spareparts', {
  key: 'spareparts',
  default: () => [],
  query: computed(() => ({
    search: sparepartQuery.value.trim() || undefined,
  })),
  watch: false,
})

const searchSparepart = debounce(() => {
  refreshSparepart()
}, 500)

watch(sparepartQuery, () => {
  searchSparepart()
})

const showForm = ref(false)
const formType = ref<'operation' | 'sparepart' | 'checkout' | 'receipt' | null>(null)

const createOperationForm = (): OperationForm => ({
  name: '',
  default_price: 0,
})
const createSparepartForm = (): SparepartForm => ({
  name: '',
  default_price: 0,
})
const createCheckoutForm = (): CheckoutForm => ({
  notes: '',
  paymentMethod: 'CASH',
})
const createReceiptForm = (): ReceiptForm => ({
  phone: '',
  checkoutResponse: null,
})

const operationForm = ref<OperationForm>(createOperationForm())
const sparepartForm = ref<SparepartForm>(createSparepartForm())
const checkoutForm = ref<CheckoutForm>(createCheckoutForm())
const receiptForm = ref<ReceiptForm>(createReceiptForm())

const addItemToCart = (data: Operation | Sparepart, type: 'operation' | 'sparepart') => {
  const cartLine: CartLine = {
    lineId: crypto.randomUUID(),
    refId: data.id,
    type: type,
    name: data.name,
    unitPrice: data.default_price,
    qty: 1,
  }
  cart.addItem(cartLine)
}

const openForm = (type: 'operation' | 'sparepart' | 'checkout' | 'receipt') => {
  formType.value = type

  switch (type) {
    case 'operation':
      operationForm.value = createOperationForm()
      break
    case 'sparepart':
      sparepartForm.value = createSparepartForm()
      break
    case 'checkout':
      checkoutForm.value = createCheckoutForm()
      break
    case 'receipt':
      break
  }

  showForm.value = true
}

const closeForm = () => {
  showForm.value = false
  formType.value = null
}

const submitForm = async () => {
  try {
    switch (formType.value) {
      case 'operation':
        const createdOperation = await $fetch('/api/operations', {
          method: 'POST',
          body: operationForm.value,
        })

        operations.value.push(createdOperation)
        addItemToCart(createdOperation, 'operation')
        closeForm()
        break
      case 'sparepart':
        const createdSparepart = await $fetch('/api/spareparts', {
          method: 'POST',
          body: sparepartForm.value,
        })

        spareparts.value.push(createdSparepart)
        addItemToCart(createdSparepart, 'sparepart')
        closeForm()
        break
      case 'checkout':
        const { paymentMethod, notes } = checkoutForm.value
        const checkoutRes = await cart
          .checkout(paymentMethod, notes)
          .then((res) => {
            cart.completeCheckout()
            toast.success('Checked out!', `Total amount: ${res.total_amount}`)
            return res
          })
          .catch((e) => {
            console.error(e)
            toast.error('Unable to checkout!', `Error: ${e}`)
          })

        if (!checkoutRes) {
          closeForm()
          return
        }

        receiptForm.value.checkoutResponse = checkoutRes

        closeForm()
        openForm('receipt')
        break
      case 'receipt':
        const receiptVal = receiptForm.value
        const checkoutResponse = receiptVal.checkoutResponse
        if (!checkoutResponse) return

        const phone = receiptVal.phone.replace(/\D/g, '')
        const normalizedPhone = phone.startsWith('0') ? `62${phone.slice(1)}` : phone
        if (!normalizedPhone) {
          throw new Error('Phone number is required')
        }

        const message = generateReceiptMsg(checkoutResponse)
        const uri = `https://wa.me/${normalizedPhone}?text=${encodeURIComponent(message)}`

        window.open(uri, '_blank', 'noopener,noreferrer')

        cart.completeCheckout()

        receiptForm.value = createReceiptForm()
        checkoutForm.value = createCheckoutForm()

        closeForm()
        break
      default:
        return
    }
  } catch (e) {
    console.error(`failed to process ${formType.value}: `, e)
  }
}

onMounted(() => {
  cart.restoreCart()
})
</script>

<template>
  <div class="grid grid-cols-4 min-h-0 h-full overflow-hidden">
    <div class="col-span-3 flex flex-col gap-3 p-3 min-h-0 overflow-hidden">
      <div class="flex items-center justify-between">
        <h6 class="font-medium text-xl">Operations</h6>
        <div class="flex gap-3">
          <input
            v-model="operationQuery"
            type="text"
            placeholder="Filter Operations..."
            class="px-2! h-7! text-sm"
          />
          <button
            class="gap-1.5! px-2! h-7! text-sm text-slate-50 bg-blue-500 hover:bg-blue-600"
            @click="openForm('operation')"
          >
            <span class="icon-[tabler--plus]"></span>
            <span>Add New Operation</span>
          </button>
        </div>
      </div>
      <hr />
      <div v-if="operationPending" class="text-center">Loading...</div>
      <div v-else-if="operationError" class="flex flex-col items-center gap-3">
        <span>Failed to load operations.</span>
        <button class="hover:bg-slate-50 border border-slate-300" @click="refreshOperation()">
          Retry
        </button>
      </div>
      <div v-else-if="operations?.length <= 0" class="text-center">No operation found.</div>
      <div v-else class="no-scrollbar shrink-0 flex gap-3 overflow-x-auto">
        <OperationCatalogCard
          v-for="item in operations"
          :key="item.id"
          :data="item"
          :is-in-cart="cart.isInCart(item.id)"
          @add-item="addItemToCart"
          @remove-item="cart.removeItem"
        />
      </div>
      <div></div>

      <div class="flex items-center justify-between">
        <h6 class="font-medium text-xl">Spareparts</h6>
        <div class="flex gap-3">
          <input
            v-model="sparepartQuery"
            type="text"
            placeholder="Filter Spareparts..."
            class="px-2! h-7! text-sm"
          />
          <button
            class="gap-1.5! px-2! h-7! text-sm text-slate-50 bg-blue-500 hover:bg-blue-600"
            @click="openForm('sparepart')"
          >
            <span class="icon-[tabler--plus]"></span>
            <span>Add New Sparepart</span>
          </button>
        </div>
      </div>
      <hr />
      <div v-if="sparepartPending" class="text-center">Loading...</div>
      <div v-else-if="sparepartError" class="flex flex-col items-center gap-3">
        <span>Failed to load spareparts.</span>
        <button class="hover:bg-slate-50 border border-slate-300" @click="refreshSparepart()">
          Retry
        </button>
      </div>
      <div v-else-if="spareparts?.length <= 0" class="text-center">No sparepart found.</div>
      <div v-else class="no-scrollbar grid grid-cols-4 gap-3 min-h-0 max-h-full overflow-y-auto">
        <SparepartCatalogCard
          v-for="item in spareparts"
          :key="item.id"
          :data="item"
          :qty="cart.getItemQty(item.id)"
          :is-in-cart="cart.isInCart(item.id)"
          @add-item="addItemToCart"
          @inc-qty="cart.incQty"
          @dec-qty="cart.decQty"
        />
      </div>
    </div>
    <div class="flex flex-col p-3 min-h-0 h-full bg-slate-100 border-l border-slate-300">
      <div class="flex items-center">
        <h6 class="font-medium text-xl mr-auto">Transaction Cart</h6>
        <button
          v-if="cart.items.length > 0"
          class="justify-center px-0! size-7! text-slate-700 border border-slate-300"
          @click="cart.clearCart"
        >
          <span class="icon-[tabler--trash]"></span>
        </button>
      </div>
      <hr class="my-3" />
      <div class="flex flex-col gap-1.5 min-h-0 h-full overflow-y-auto">
        <template v-if="cart.items.length > 0">
          <CartItem
            v-for="item in cart.items"
            :key="item.lineId"
            :data="item"
            :qty="cart.getItemQty(item.refId)"
            @remove-item="cart.removeItem"
            @inc-qty="cart.incQty"
            @dec-qty="cart.decQty"
            @update-price="cart.updatePrice"
          />
        </template>
        <p v-else class="text-sm text-center text-slate-500">No items in cart.</p>
      </div>
      <hr class="my-3" />
      <div class="flex flex-col gap-1.5">
        <div class="flex justify-between text-sm text-slate-500">
          <p>Total Operations</p>
          <p>Rp. {{ cart.getOperationAmount.toLocaleString('id-ID') }}</p>
        </div>
        <div class="flex justify-between text-sm text-slate-500">
          <p>Total Spareparts</p>
          <p>Rp. {{ cart.getSparepartAmount.toLocaleString('id-ID') }}</p>
        </div>
        <div class="flex justify-between font-medium">
          <p>Grand Total</p>
          <p>Rp. {{ cart.getGrandTotal.toLocaleString('id-ID') }}</p>
        </div>
      </div>
      <hr class="my-3" />
      <button
        :disabled="cart.items.length <= 0"
        class="shrink-0 justify-center text-slate-50 bg-blue-500 hover:bg-blue-600"
        @click="openForm('checkout')"
      >
        <span>Checkout</span>
      </button>
    </div>

    <UiDialog v-model="showForm">
      <div class="flex flex-col p-4 bg-slate-50 border-border-slate-300 shadow rounded-md">
        <div class="flex items-center justify-between gap-3">
          <h6 class="font-medium text-xl">
            <span class="capitalize">{{ formType }}</span> Form
          </h6>
          <button class="hover:bg-slate-200" @click="closeForm">
            <span class="icon-[tabler--x]"></span>
          </button>
        </div>
        <hr class="my-3" />
        <OperationForm v-if="formType === 'operation'" v-model="operationForm" />
        <SparepartForm v-else-if="formType === 'sparepart'" v-model="sparepartForm" />
        <CheckoutForm v-else-if="formType === 'checkout'" v-model="checkoutForm" />
        <CheckoutReceiptForm v-else-if="formType === 'receipt'" v-model="receiptForm" :receipt="receiptForm.checkoutResponse" />
        <hr class="my-3" />
        <div class="flex justify-end gap-3">
          <button class="text-slate-700 border border-slate-300" @click="closeForm">Cancel</button>
          <button class="text-slate-50 bg-blue-500 hover:bg-blue-600" @click="submitForm">
            Submit
          </button>
        </div>
      </div>
    </UiDialog>
  </div>
</template>
