module Main where

-- @dependencies: console prelude

import Prelude
import Effect.Console (log)

foreign import data Id :: forall (a :: Type). a -> a

identityCheck :: forall (@f :: forall (a :: Type). a -> a). Int
identityCheck = 0

identityPass :: Int
identityPass = identityCheck @Id

foreign import data Const :: forall a b. a -> b -> a

constCheck :: forall (a :: Type) (@f :: forall (b :: Type). b -> a). Int
constCheck = 0

constPass :: Int
constPass = constCheck @(Const Int)

-- Type variables in class heads and data declarations are always visible.

class ConstClass a where
  constClass :: forall @b. a -> b -> a
    
instance ConstClass a where
  constClass a _ = a

constClassInt = constClass @Int @Number

data Tree a = Leaf a | Branch (Tree a) (Tree a)

treeInt :: Int -> Tree Int
treeInt = Leaf @Int

treeInt' :: Tree Int -> Tree Int -> Tree Int
treeInt' = Branch @Int

-- Non-initial visible binders and interleaved invisible/visible binders (gopurs#35)

flipConst :: forall a @b. a -> b -> b
flipConst _ x = x

flipConstPass :: Boolean
flipConstPass = flipConst @Boolean 42 true

interleaved :: forall a @b c @d. a -> b -> c -> d -> d
interleaved _ _ _ d = d

interleavedPass :: String
interleavedPass = interleaved @Boolean @String 1 true 2.0 "ok"

skipBinder :: forall @a @b. a -> b -> b
skipBinder _ b = b

skipBinderPass :: Boolean
skipBinderPass = skipBinder @_ @Boolean 42 true

class MixedClass a where
  mixedClass :: forall x @b. a -> x -> b -> b

instance MixedClass a where
  mixedClass _ _ b = b

mixedClassPass :: Boolean
mixedClassPass = mixedClass @Int @Boolean 1 "ignored" true

main =
  if flipConstPass && skipBinderPass && mixedClassPass && interleavedPass == "ok" then
    log "Done"
  else
    log "Fail"
