export default defineAppConfig({
  ui: {
    colors: {
      primary: 'amber',
      neutral: 'zinc',
      success: 'emerald'
    },
    badge: {
      defaultVariants: {
        color: 'neutral',
        variant: 'subtle'
      }
    },
    button: {
      variants: {
        size: {
          md: {
            leadingIcon: 'size-4',
            trailingIcon: 'size-4'
          }
        }
      }
    },
    input: {
      variants: {
        size: {
          md: {
            leadingIcon: 'size-4',
            trailingIcon: 'size-4'
          }
        }
      }
    },
    inputMenu: {
      variants: {
        size: {
          md: {
            leadingIcon: 'size-4',
            trailingIcon: 'size-4'
          }
        }
      }
    },
    select: {
      variants: {
        size: {
          md: {
            leadingIcon: 'size-4',
            trailingIcon: 'size-4'
          }
        }
      }
    },
    tabs: {
      variants: {
        size: {
          md: {
            trigger: 'gap-2',
            leadingIcon: 'size-4'
          }
        }
      }
    },
    formField: {
      slots: {
        description: 'text-xs',
        hint: 'text-xs',
        help: 'mt-1.5 text-xs',
        error: 'mt-1.5 text-xs'
      }
    },
    dropdownMenu: {
      slots: {
        label: 'text-xs font-medium text-muted'
      },
      variants: {
        size: {
          md: {
            item: 'gap-2',
            itemLeadingIcon: 'size-4',
            itemTrailingIcon: 'size-4'
          }
        }
      }
    },
    table: {
      slots: {
        root: 'border border-default',
        thead: 'bg-muted/50',
        th: 'px-3 py-2 font-mono text-[11px] font-normal text-muted',
        td: 'px-3 py-2.5 text-sm'
      }
    },
    empty: {
      slots: {
        root: 'bg-[radial-gradient(var(--ui-border)_1px,transparent_1px)] bg-size-[16px_16px]',
        avatar: 'rounded-none bg-primary/10 ring ring-inset ring-primary/25 [&>[data-slot=icon]]:text-primary'
      },
      variants: {
        size: {
          md: {
            title: 'text-sm font-semibold'
          }
        }
      }
    },
    pageCard: {
      slots: {
        container: 'p-4 sm:p-5',
        title: 'text-sm',
        description: 'text-sm'
      }
    },
    dashboardSidebar: {
      slots: {
        root: 'min-h-0 min-w-12 bg-muted/40',
        body: 'gap-0 px-2 py-3'
      }
    },
    dashboardPanel: {
      slots: {
        root: 'min-h-0'
      }
    },
    navigationMenu: {
      slots: {
        label: 'font-medium text-muted',
        separator: 'h-2 bg-transparent'
      },
      variants: {
        orientation: {
          vertical: {
            link: 'gap-2.5 py-1.25 font-normal',
            linkLeadingIcon: 'size-4'
          }
        }
      },
      compoundVariants: [{
        orientation: 'vertical',
        variant: 'pill',
        active: true,
        class: {
          link: 'font-medium text-highlighted after:absolute after:inset-y-1.5 after:start-0 after:w-0.5 after:bg-primary'
        }
      }, {
        orientation: 'vertical',
        collapsed: true,
        class: {
          link: 'justify-center',
          separator: 'my-2 h-px bg-(--ui-border)'
        }
      }]
    },
    modal: {
      slots: {
        header: 'min-h-0 px-5 py-4 sm:px-5',
        body: 'p-5 sm:p-5',
        footer: 'justify-end gap-2 px-5 py-3 sm:px-5'
      }
    },
    pageHeader: {
      slots: {
        root: 'shrink-0 border-b border-default px-4 py-3 sm:px-6',
        wrapper: 'flex-row flex-wrap items-center justify-between gap-x-4 gap-y-2',
        headline: 'mb-1 text-xs font-normal text-muted',
        title: 'text-lg font-semibold tracking-tight sm:text-lg',
        description: 'text-sm',
        links: 'gap-2'
      },
      variants: {
        title: {
          true: {
            description: 'mt-0.5'
          }
        }
      }
    },
    authForm: {
      slots: {
        header: 'text-start',
        title: 'tracking-tight',
        description: 'mt-1.5 text-sm',
        form: 'space-y-4'
      }
    }
  }
})
