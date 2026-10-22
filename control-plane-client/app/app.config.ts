export default defineAppConfig({
  ui: {
    colors: {
      primary: 'amber',
      neutral: 'slate',
      success: 'emerald'
    },
    badge: {
      defaultVariants: {
        color: 'neutral',
        variant: 'subtle'
      }
    },
    table: {
      slots: {
        root: 'border border-default',
        thead: 'bg-muted/50',
        th: 'py-2.5 font-mono text-[11px] font-normal text-muted',
        td: 'text-sm'
      }
    },
    empty: {
      slots: {
        root: 'bg-[radial-gradient(var(--ui-border)_1px,transparent_1px)] bg-size-[16px_16px]',
        avatar: 'rounded-none bg-primary/10 ring ring-inset ring-primary/25 [&>[data-slot=icon]]:text-primary'
      }
    },
    dashboardSidebar: {
      slots: {
        root: 'bg-muted/40',
        footer: 'border-t border-default'
      }
    },
    navigationMenu: {
      compoundVariants: [{
        orientation: 'vertical',
        variant: 'pill',
        active: true,
        class: {
          link: 'text-highlighted after:absolute after:inset-y-1.5 after:start-0 after:w-0.5 after:bg-primary'
        }
      }]
    },
    modal: {
      slots: {
        footer: 'justify-end gap-2'
      }
    },
    pageHeader: {
      slots: {
        root: 'border-none py-0',
        wrapper: 'flex-row flex-wrap items-center justify-between',
        title: 'text-2xl font-semibold tracking-tight',
        description: 'text-sm'
      },
      variants: {
        title: {
          true: {
            description: 'mt-1'
          }
        }
      }
    }
  }
})
