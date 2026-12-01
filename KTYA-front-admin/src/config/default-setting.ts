import type { LayoutSetting } from '~@/stores/app'

export default {
  'title': 'KTYA-blog',
  'theme': 'light',
  'logo': 'https://thirdqq.qlogo.cn/g?b=sdk&k=gKJBdGO66DWqOWlOS2RZuw&kti=Z0_tlxHyHcE&s=140&t=1733240216',
  'collapsed': false,
  'drawerVisible': true,
  'colorPrimary': '#1677FF',
  'layout': 'mix',
  'contentWidth': 'Fluid',
  'fixedHeader': false,
  'fixedSider': true,
  'splitMenus': false,
  'header': true,
  'menu': true,
  'watermark': false,
  'menuHeader': true,
  'footer': false,
  'colorWeak': false,
  'multiTab': true,
  'multiTabFixed': false,
  'keepAlive': true,
  'accordionMode': false,
  'leftCollapsed': true,
  'headerHeight': 48,
  'copyright': 'ruyu-blog 2024',
  'animationName': 'slide-fadein-right',
} as LayoutSetting

export const animationNameList = [
  {
    label: 'None',
    value: 'none',
  },
  {
    label: 'Fadein Up',
    value: 'slide-fadein-up',
  },
  {
    label: 'Fadein Right',
    value: 'slide-fadein-right',
  },
  {
    label: 'Zoom Fadein',
    value: 'zoom-fadein',
  },
  {
    label: 'Fadein',
    value: 'fadein',
  },
]
export type AnimationNameValueType = 'none' | 'slide-fadein-up' | 'slide-fadein-right' | 'zoom-fadein' | 'fadein'