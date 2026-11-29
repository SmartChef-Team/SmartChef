import { useEffect } from 'react'
import { MockNotice } from '../components/MockNotice'
import { loadSmartChefFridge } from '../mocks'
import { useSmartChefStore } from '../store/smartchef'
import { FridgeView } from './smartchef/FridgeView'

export function FridgePage() {
  const fridge = useSmartChefStore((state) => state.fridge)
  const fridgeLoaded = useSmartChefStore((state) => state.fridgeLoaded)
  const initializeFridge = useSmartChefStore(
    (state) => state.initializeFridge,
  )
  const addFridgeProduct = useSmartChefStore(
    (state) => state.addFridgeProduct,
  )
  const removeFridgeProduct = useSmartChefStore(
    (state) => state.removeFridgeProduct,
  )

  useEffect(() => {
    if (fridgeLoaded) return

    let cancelled = false
    loadSmartChefFridge().then((items) => {
      if (!cancelled) initializeFridge(items)
    })
    return () => {
      cancelled = true
    }
  }, [fridgeLoaded, initializeFridge])

  return (
    <>
      <MockNotice />
      {fridgeLoaded ? (
        <FridgeView
          fridge={fridge}
          onAddProduct={addFridgeProduct}
          onRemoveProduct={removeFridgeProduct}
        />
      ) : (
        <p className="hn" style={{ marginTop: 20 }}>
          Загружаем…
        </p>
      )}
    </>
  )
}
