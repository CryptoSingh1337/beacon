export default defineAppConfig({
  ui: {
    colors: {
      primary: 'amber',
      neutral: 'graphite',
      success: 'emerald'
    },
    accordion: {
      slots: {
        trigger: 'gap-2 rounded-none px-4 py-2.5 hover:bg-elevated/50 focus-visible:-outline-offset-3 sm:px-6',
        body: 'px-4 pt-1 pb-4 sm:px-6',
        trailingIcon: 'size-4'
      }
    },
    badge: {
      variants: {
        size: {
          md: {
            base: 'gap-1.5 px-1.5 py-0.5'
          }
        }
      },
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
          sm: {
            base: 'text-xs'
          },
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
          sm: {
            base: 'text-xs'
          },
          md: {
            leadingIcon: 'size-4',
            trailingIcon: 'size-4'
          }
        }
      }
    },
    inputTags: {
      variants: {
        size: {
          sm: {
            base: 'text-xs'
          }
        }
      }
    },
    inputDate: {
      variants: {
        size: {
          sm: {
            base: 'text-xs'
          }
        }
      }
    },
    select: {
      variants: {
        size: {
          sm: {
            base: 'text-xs'
          },
          md: {
            leadingIcon: 'size-4',
            trailingIcon: 'size-4'
          }
        }
      }
    },
    selectMenu: {
      variants: {
        size: {
          sm: {
            base: 'text-xs'
          },
          md: {
            leadingIcon: 'size-4',
            trailingIcon: 'size-4'
          }
        }
      }
    },
    textarea: {
      variants: {
        size: {
          sm: {
            base: 'text-xs'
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
      },
      compoundVariants: [{
        orientation: 'horizontal',
        variant: 'link',
        class: {
          root: 'min-h-0 flex-1 gap-0',
          list: 'mb-0 bg-default p-0 px-1 sm:px-3',
          trigger: 'py-2.5 data-[state=active]:text-highlighted',
          indicator: 'h-0.5',
          content: 'flex min-h-0 flex-1 flex-col'
        }
      }, {
        variant: 'pill',
        class: {
          indicator: 'transition-none',
          trigger: 'transition-none'
        }
      }, {
        orientation: 'horizontal',
        variant: 'pill',
        size: 'xs',
        class: {
          list: 'p-0.5',
          indicator: 'inset-y-0.5'
        }
      }]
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
        th: 'h-8 px-2.5 py-0 text-xs font-medium whitespace-nowrap text-muted first:ps-4 last:pe-4 sm:first:ps-6 sm:last:pe-6',
        td: 'h-9.25 px-2.5 py-1 text-sm first:ps-4 last:pe-4 sm:first:ps-6 sm:last:pe-6',
        tr: 'data-[selectable=true]:cursor-pointer',
        separator: 'bg-(--ui-border)',
        empty: 'py-8',
        loading: 'py-8'
      },
      variants: {
        sticky: {
          header: {
            thead: 'bg-default backdrop-blur-none'
          }
        }
      },
      defaultVariants: {
        sticky: 'header'
      }
    },
    empty: {
      slots: {
        root: 'flex-1 justify-start bg-default py-16 sm:py-16 lg:py-16',
        title: 'rounded-md border border-default px-2.5 py-1'
      },
      variants: {
        size: {
          md: {
            title: 'text-sm font-normal'
          }
        }
      },
      defaultVariants: {
        variant: 'naked'
      }
    },
    pageCard: {
      slots: {
        container: 'p-6 sm:p-8',
        title: 'text-sm',
        description: 'text-sm'
      }
    },
    dashboardSidebar: {
      slots: {
        root: 'min-h-0 min-w-12 bg-default',
        body: 'gap-0 px-2 py-3'
      }
    },
    dashboardPanel: {
      slots: {
        root: 'min-h-0',
        body: 'gap-0 bg-canvas p-0 sm:gap-0 sm:p-0'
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
          link: 'font-medium text-highlighted before:bg-selected after:absolute after:inset-y-1.5 after:start-0 after:w-0.5 after:bg-primary'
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
        root: 'flex min-h-14 shrink-0 flex-col justify-center border-b border-default bg-default px-4 py-3 sm:px-6',
        container: 'flex flex-wrap items-center gap-x-3 gap-y-1',
        wrapper: 'contents',
        headline: 'mb-1 flex flex-wrap items-center gap-1.5 text-xs font-normal text-muted',
        title: 'min-w-0 text-lg font-semibold tracking-tight sm:text-lg',
        description: 'order-last w-full text-sm lg:order-none lg:w-auto lg:min-w-0 lg:flex-1 lg:before:me-3 lg:before:text-dimmed lg:before:content-["·"]',
        links: 'ms-auto gap-2 lg:order-last'
      },
      variants: {
        title: {
          true: {
            description: 'mt-0'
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
