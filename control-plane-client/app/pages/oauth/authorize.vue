<script setup lang="ts">
import type { ButtonProps } from '@nuxt/ui'

useSeoMeta({ title: 'Connect an app' })
definePageMeta({
  layout: 'auth',
  key: route => route.fullPath
})

const route = useRoute()
const { user, clear } = useUserSession()
const { notifyFailure } = useNotify()
const { oauthAuthorizationQuery, authorizeOAuthClient } = useOAuth()
const request = oauthAuthorizeSchema.safeParse(route.query).data
const leaving = ref<'approve' | 'deny'>()

const { data: authorization, error, isPending, refresh, refetch } = useQuery({
  ...oauthAuthorizationQuery(request ?? { client_id: '', redirect_uri: '' }),
  enabled: !!request
})
if (request && isPending.value) {
  await refresh()
}

const redirectHost = computed(() => authorization.value && new URL(authorization.value.redirect_uri).host)

const goToProjects: ButtonProps = { label: 'Go to projects', color: 'neutral', variant: 'link', to: '/dashboard' }
const retryAction: ButtonProps = { label: 'Try again', variant: 'link', onClick: () => refetch() }

const failure = computed(() => {
  if (!request) {
    return { title: 'This connection link is incomplete', description: 'Start connecting again from the app.', actions: [goToProjects] }
  }
  if (authorization.value || !error.value) {
    return undefined
  }
  if (error.value.status === 400) {
    return { title: 'This connection request isn\'t valid', description: error.value.data?.message, actions: [goToProjects] }
  }
  return { title: 'We couldn\'t check this connection request', description: error.value.data?.message, actions: [retryAction, goToProjects] }
})

const { mutate: approve, isLoading: approving } = useMutation({
  mutation: authorizeOAuthClient,
  onSuccess: async ({ redirect_to }) => {
    leaving.value = 'approve'
    await navigateTo(redirect_to, { external: true, replace: true })
  },
  onError: notifyFailure
})

function onApprove() {
  if (request) {
    approve(request)
  }
}

async function deny() {
  if (!authorization.value) {
    return
  }
  const redirectTo = new URL(authorization.value.redirect_uri)
  redirectTo.searchParams.set('error', 'access_denied')
  if (request?.state) {
    redirectTo.searchParams.set('state', request.state)
  }
  leaving.value = 'deny'
  await navigateTo(redirectTo.toString(), { external: true, replace: true })
}

async function switchAccount() {
  await clear()
  await navigateTo({ path: route.path, query: route.query, force: true })
}
</script>

<template>
  <UPageCard class="w-full">
    <div
      v-if="failure"
      class="flex flex-col gap-4"
    >
      <div>
        <h1 class="text-xl font-semibold tracking-tight text-highlighted">
          {{ failure.title }}
        </h1>
        <p class="mt-1.5 text-sm text-muted">
          {{ failure.description }}
        </p>
      </div>
      <div class="flex flex-wrap gap-x-4 gap-y-2">
        <UButton
          v-for="action in failure.actions"
          :key="action.label"
          v-bind="action"
          class="px-0"
        />
      </div>
    </div>

    <div
      v-else-if="authorization && user"
      class="flex flex-col gap-6"
    >
      <div>
        <h1 class="text-xl font-semibold tracking-tight break-words text-highlighted">
          Connect {{ authorization.client_name }} to Beacon
        </h1>
        <p class="mt-1.5 text-sm break-words text-muted">
          {{ authorization.client_name }} wants to use Beacon's MCP tools as you.
        </p>
      </div>

      <dl class="grid gap-4 text-sm">
        <div>
          <dt class="font-medium text-default">
            Returns to
          </dt>
          <dd class="mt-1 font-mono break-all text-highlighted">
            {{ redirectHost }}
          </dd>
        </div>
        <div>
          <dt class="font-medium text-default">
            Signed in as
          </dt>
          <dd class="mt-1 flex items-center justify-between gap-3">
            <UUser
              :name="user.name"
              :description="user.email"
              :avatar="{ src: user.image, alt: user.name }"
              class="min-w-0"
            />
            <UButton
              label="Switch account"
              color="neutral"
              variant="link"
              class="shrink-0 px-0"
              :disabled="approving || !!leaving"
              @click="switchAccount"
            />
          </dd>
        </div>
      </dl>

      <p class="text-sm text-muted">
        It can do what you can in every project: read projects and flags, and create, change, promote and delete flags.
        Disconnect it any time in Account → Connected apps.
      </p>

      <div class="flex flex-col gap-2">
        <UButton
          label="Approve"
          size="lg"
          block
          :loading="approving || leaving === 'approve'"
          :disabled="!!leaving"
          @click="onApprove"
        />
        <UButton
          label="Deny"
          size="lg"
          color="neutral"
          variant="subtle"
          block
          :loading="leaving === 'deny'"
          :disabled="approving || !!leaving"
          @click="deny"
        />
      </div>
    </div>
  </UPageCard>
</template>
