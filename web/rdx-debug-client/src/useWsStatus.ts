import { useEffect, useState } from 'react'

import { getWSState, subscribeWS, type WSClientState } from './wsClient'

export const useWsStatus = () => {
  const [state, setState] = useState<WSClientState>(getWSState())

  useEffect(() => {
    const unsubscribe = subscribeWS(setState)
    return () => unsubscribe()
  }, [])

  return state
}
