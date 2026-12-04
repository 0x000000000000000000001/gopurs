module Gopurs.Host.Watch
  ( waitForSourceChange
  ) where

import Effect (Effect)

-- | Block in the foreground until any watched file changes (returns `true`)
-- | or `SIGINT`/`SIGTERM` is received (returns `false`). Zero background daemon.
foreign import waitForSourceChange :: Array String -> Int -> Effect Boolean
